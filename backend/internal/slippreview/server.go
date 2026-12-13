package slippreview

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	slipreader "github.com/Muegoo/slip-reader"
	"github.com/Muegoo/slip-reader/ocr"
	_ "golang.org/x/image/webp"
	"golang.org/x/text/unicode/norm"
)

const (
	AllowedOrigin   = "http://127.0.0.1:5174"
	AllowedHost     = "127.0.0.1:8867"
	maxImageBytes   = 10 << 20
	maxBodyBytes    = maxImageBytes + 64<<10
	maxPixels       = 36_000_000
	maxDimension    = 12_000
	maxOCRDimension = 2_000
	ocrTimeout      = 90 * time.Second
)

type Reader interface {
	Read(context.Context, []byte) (*slipreader.Document, error)
}

type Server struct {
	reader  Reader
	limit   chan struct{}
	timeout time.Duration
}

func New(reader Reader) *Server {
	return &Server{reader: reader, limit: make(chan struct{}, 2), timeout: ocrTimeout}
}

type errorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Host != AllowedHost {
		s.writeError(w, http.StatusMisdirectedRequest, "invalid_image", "คำขอไม่ถูกต้อง")
		return
	}
	origin := r.Header.Get("Origin")
	if origin != AllowedOrigin || origin == "null" {
		s.writeError(w, http.StatusForbidden, "invalid_image", "ไม่อนุญาตต้นทางคำขอนี้")
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", AllowedOrigin)
	w.Header().Set("Vary", "Origin")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	switch {
	case r.URL.Path == "/health" && r.Method == http.MethodGet:
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	case r.URL.Path == "/read" && r.Method == http.MethodPost:
		s.read(w, r)
	default:
		http.NotFound(w, r)
	}
}

// HandleRead ประมวลผลคำขออ่านสลิปแบบไม่ผูกกับ loopback Host/Origin
// ใช้สำหรับ mount หลัง auth middleware ใน cmd/api (POST /api/slips/read)
func (s *Server) HandleRead(w http.ResponseWriter, r *http.Request) {
	s.read(w, r)
}

func (s *Server) read(w http.ResponseWriter, r *http.Request) {
	select {
	case s.limit <- struct{}{}:
		defer func() { <-s.limit }()
	default:
		w.Header().Set("Retry-After", "1")
		s.writeError(w, http.StatusTooManyRequests, "busy", "ระบบกำลังประมวลผล กรุณาลองอีกครั้ง")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
	if err != nil || len(body) > maxBodyBytes {
		s.writeError(w, http.StatusRequestEntityTooLarge, "too_large", "คำขอมีขนาดเกินกำหนด")
		return
	}
	imageBytes, code, err := readUpload(r, body)
	if err != nil {
		status := http.StatusBadRequest
		if code == "too_large" {
			status = http.StatusRequestEntityTooLarge
		}
		s.writeError(w, status, code, err.Error())
		return
	}
	if err := validateImage(imageBytes); err != nil {
		code := "invalid_image"
		status := http.StatusBadRequest
		if errors.Is(err, errUnsupportedType) {
			code, status = "unsupported_type", http.StatusUnsupportedMediaType
		} else if errors.Is(err, errTooLarge) {
			code, status = "too_large", http.StatusRequestEntityTooLarge
		}
		s.writeError(w, status, code, validationMessage(code))
		return
	}
	ocrBytes := prepareImageForOCR(imageBytes)
	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()
	var result response
	if direct, ok := s.reader.(DirectReader); ok {
		res, err := direct.ReadDirect(ctx, ocrBytes)
		if err != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
				s.writeError(w, http.StatusGatewayTimeout, "ocr_timeout", "อ่านภาพไม่ทันเวลา กรุณาลองอีกครั้ง")
				return
			}
			if r.Context().Err() != nil {
				return
			}
			s.writeError(w, http.StatusBadGateway, "ocr_unavailable", "ระบบอ่านภาพยังไม่พร้อมใช้งาน")
			return
		}
		if res == nil {
			s.writeError(w, http.StatusBadGateway, "ocr_unavailable", "ระบบอ่านภาพยังไม่พร้อมใช้งาน")
			return
		}
		result = *res
	} else {
		doc, err := s.reader.Read(ctx, ocrBytes)
		if err != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
				s.writeError(w, http.StatusGatewayTimeout, "ocr_timeout", "อ่านภาพไม่ทันเวลา กรุณาลองอีกครั้ง")
				return
			}
			if r.Context().Err() != nil {
				return
			}
			s.writeError(w, http.StatusBadGateway, "ocr_unavailable", "ระบบอ่านภาพยังไม่พร้อมใช้งาน")
			return
		}
		if doc == nil {
			s.writeError(w, http.StatusBadGateway, "ocr_unavailable", "ระบบอ่านภาพยังไม่พร้อมใช้งาน")
			return
		}
		result = makeResult(doc)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

func (s *Server) writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	var response errorResponse
	response.Error.Code = code
	response.Error.Message = message
	_ = json.NewEncoder(w).Encode(response)
}

var (
	errUnsupportedType = errors.New("unsupported image type")
	errTooLarge        = errors.New("image too large")
)

func readUpload(r *http.Request, body []byte) ([]byte, string, error) {
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
		return nil, "invalid_image", errors.New("กรุณาเลือกรูปภาพ")
	}
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	part, err := reader.NextPart()
	if err != nil {
		return multipartError(r, err)
	}
	if part.FormName() != "file" || part.FileName() == "" {
		_ = part.Close()
		return nil, "invalid_image", errors.New("กรุณาเลือกรูปภาพในช่อง file")
	}
	data, readErr := io.ReadAll(io.LimitReader(part, maxImageBytes+1))
	_ = part.Close()
	if readErr != nil {
		return multipartError(r, readErr)
	}
	if len(data) > maxImageBytes {
		return nil, "too_large", errors.New("รูปภาพมีขนาดเกิน 10 MiB")
	}
	_, err = reader.NextPart()
	if err == nil {
		return nil, "invalid_image", errors.New("รองรับรูปภาพได้ครั้งละหนึ่งไฟล์")
	}
	if !errors.Is(err, io.EOF) {
		return multipartError(r, err)
	}
	return data, "", nil
}

func multipartError(_ *http.Request, err error) ([]byte, string, error) {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return nil, "too_large", errors.New("คำขอมีขนาดเกินกำหนด")
	}
	return nil, "invalid_image", errors.New("อ่านข้อมูลรูปภาพไม่สำเร็จ")
}

func validateImage(data []byte) error {
	if len(data) == 0 {
		return errors.New("invalid image")
	}
	mimeType := sniffImageType(data)
	format := ""
	switch mimeType {
	case "image/jpeg":
		format = "jpeg"
	case "image/png":
		format = "png"
	case "image/webp":
		format = "webp"
	default:
		return errUnsupportedType
	}
	config, decodedFormat, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || decodedFormat != format || config.Width <= 0 || config.Height <= 0 {
		return errors.New("invalid image")
	}
	if config.Width > maxDimension || config.Height > maxDimension || int64(config.Width)*int64(config.Height) > maxPixels {
		return errTooLarge
	}
	return nil
}

func sniffImageType(data []byte) string {
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image/webp"
	}
	return http.DetectContentType(data)
}

func validationMessage(code string) string {
	switch code {
	case "unsupported_type":
		return "รองรับเฉพาะ JPEG, PNG หรือ WebP"
	case "too_large":
		return "รูปภาพมีขนาดหรือความละเอียดเกินกำหนด"
	default:
		return "ไฟล์นี้อ่านเป็นรูปภาพไม่ได้"
	}
}

// ReadResult คือผลลัพธ์มาตรฐานของการอ่านสลิปที่ใช้ร่วมกันทั้ง HTTP API และ LINE Webhook
type ReadResult = response

// AnalyzeImage ตรวจรูปภาพ ย่อขนาดไม่เกิน 2000px แล้วส่งให้ OCR หรือ Workers AI อ่าน
func AnalyzeImage(ctx context.Context, reader Reader, imageBytes []byte) (*ReadResult, error) {
	if reader == nil {
		return nil, errors.New("slip reader not configured")
	}
	if err := validateImage(imageBytes); err != nil {
		return nil, err
	}
	ocrBytes := prepareImageForOCR(imageBytes)
	if direct, ok := reader.(DirectReader); ok {
		res, err := direct.ReadDirect(ctx, ocrBytes)
		if err != nil {
			return nil, err
		}
		if res == nil {
			return nil, errors.New("empty slip result")
		}
		return res, nil
	}
	doc, err := reader.Read(ctx, ocrBytes)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, errors.New("empty slip document")
	}
	res := makeResult(doc)
	return &res, nil
}

type response struct {
	Document         documentResponse `json:"document"`
	Parties          partiesResponse  `json:"parties"`
	ReferenceTrusted bool             `json:"reference_trusted"`
	ReviewReasons    []string         `json:"review_reasons"`
}

type documentResponse struct {
	Type         string                `json:"type"`
	Issuer       string                `json:"issuer"`
	AmountSatang string                `json:"amount_satang"`
	OccurredAt   *string               `json:"occurred_at"`
	Counterparty string                `json:"counterparty"`
	Reference    string                `json:"reference"`
	Confidence   slipreader.Confidence `json:"confidence"`
}

type Party struct {
	Name          string `json:"name"`
	BankCode      string `json:"bank_code,omitempty"`
	AccountSuffix string `json:"account_suffix,omitempty"`
	AccountMasked string `json:"account_masked,omitempty"`
	Confidence    string `json:"confidence"`
	Complete      bool   `json:"complete"`
}

type partiesResponse struct {
	Sender    *Party `json:"sender"`
	Recipient *Party `json:"recipient"`
}

func makeResult(doc *slipreader.Document) response {
	when := (*string)(nil)
	if !doc.OccurredAt.IsZero() {
		formatted := doc.OccurredAt.Format(time.RFC3339)
		when = &formatted
	}
	sender, recipient := extractParties(doc)
	reasons := make([]string, 0, 3)
	if doc.Confidence.Amount == slipreader.LevelMissing || doc.AmountSatang <= 0 {
		reasons = append(reasons, "amount_needs_review")
	} else if doc.Confidence.Amount != slipreader.LevelHigh {
		reasons = append(reasons, "amount_needs_review")
	}
	if doc.Confidence.Counterparty != slipreader.LevelHigh || (doc.Type == slipreader.DocTypeTransfer && (recipient == nil || !recipient.Complete || recipient.Confidence != "high")) {
		reasons = append(reasons, "counterparty_needs_review")
	}
	if doc.Type == slipreader.DocTypeTransfer && (sender == nil || !sender.Complete || sender.Confidence != "high") {
		reasons = append(reasons, "sender_needs_review")
	}
	if doc.Confidence.OccurredAt != slipreader.LevelHigh || when == nil {
		reasons = append(reasons, "date_needs_review")
	}
	if doc.Issuer == slipreader.IssuerSevenEleven && isSevenElevenOrderList(doc.RawLines) {
		reasons = append(reasons, "multi_order_list_not_single_receipt")
	}
	return response{
		Document: documentResponse{
			Type: string(doc.Type), Issuer: string(doc.Issuer),
			AmountSatang: strconv.FormatInt(doc.AmountSatang, 10), OccurredAt: when,
			Counterparty: doc.Counterparty, Reference: doc.Ref, Confidence: doc.Confidence,
		},
		Parties:          partiesResponse{Sender: sender, Recipient: recipient},
		ReferenceTrusted: false,
		ReviewReasons:    reasons,
	}
}

func extractParties(doc *slipreader.Document) (*Party, *Party) {
	if doc.Type != slipreader.DocTypeTransfer {
		return nil, nil
	}
	issuer := strings.ToLower(string(doc.Issuer))
	fromLabel, toLabel := "", ""
	switch issuer {
	case "bbl":
		fromLabel, toLabel = "จาก", "ไปที่"
	case "dime", "kbank", "scb", "ktb", "ttb", "bay", "gsb":
		fromLabel, toLabel = "จาก", "ไปยัง"
	default:
		return nil, nil
	}
	senderBlock := roleBlock(doc.RawLines, fromLabel, toLabel)
	recipientBlock := roleBlock(doc.RawLines, toLabel, fromLabel)
	if len(senderBlock) == 0 && len(recipientBlock) == 0 {
		switch issuer {
		case "kbank":
			return extractKBankParties(doc)
		case "ttb":
			return extractTTBParties(doc)
		}
	}
	sender := parsePartyBlock(senderBlock)
	recipient := parsePartyBlock(recipientBlock)
	if recipient != nil && normalized(recipient.Name) == normalized(doc.Counterparty) {
		if doc.Confidence.Counterparty != slipreader.LevelHigh {
			recipient.Confidence = "low"
			recipient.Complete = false
		}
	} else {
		recipient = nil
	}
	return sender, recipient
}

func extractKBankParties(doc *slipreader.Document) (*Party, *Party) {
	lines := doc.RawLines
	kbankIdx := -1
	senderAcctIdx := -1
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if kbankIdx < 0 && strings.Contains(line, "ธ.กสิกรไทย") {
			kbankIdx = i
		}
		if kbankIdx >= 0 && i > kbankIdx && looksLikeMaskedAccount(line) {
			senderAcctIdx = i
			break
		}
	}
	if kbankIdx < 0 || senderAcctIdx < 0 {
		return nil, nil
	}

	// Sender name sits immediately before "ธ.กสิกรไทย" (after header/date/K+ logo)
	var sender *Party
	for i := kbankIdx - 1; i >= 0 && i >= kbankIdx-4; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" || isRoleMarker(line) || isMetadataHeader(line) || looksLikeDateLine(line) {
			continue
		}
		if partyNameCandidate(line) {
			sender = partyFromName(line)
			sender.BankCode = "kbank"
			sender.AccountMasked = strings.TrimSpace(lines[senderAcctIdx])
			break
		}
	}

	// Recipient block sits between senderAcctIdx+1 and metadata/amount section
	var recipient *Party
	if strings.TrimSpace(doc.Counterparty) != "" {
		recipient = &Party{
			Name:       strings.TrimSpace(doc.Counterparty),
			Confidence: string(doc.Confidence.Counterparty),
			Complete:   doc.Confidence.Counterparty == slipreader.LevelHigh,
		}
		for j := senderAcctIdx + 1; j < len(lines); j++ {
			line := strings.TrimSpace(lines[j])
			if isMetadataHeader(line) || strings.HasPrefix(line, "จำนวน") || strings.HasPrefix(line, "ค่าธรรมเนียม") || strings.HasPrefix(line, "เลขที่รายการ") {
				break
			}
			if recipient.BankCode == "" {
				if code := bankCodeForLine(line); code != "" {
					recipient.BankCode = code
				} else if strings.Contains(strings.ToLower(line), "promptpay") || strings.Contains(line, "พร้อมเพย์") {
					recipient.BankCode = "promptpay"
				} else if strings.Contains(strings.ToLower(line), "truemoney") {
					recipient.BankCode = "truemoney"
				} else if strings.EqualFold(line, "ttb") || strings.EqualFold(line, "utb") {
					recipient.BankCode = "ttb"
				}
			}
			if recipient.AccountMasked == "" && looksLikeMaskedAccount(line) {
				recipient.AccountMasked = line
			}
		}
	}
	return sender, recipient
}

func extractTTBParties(doc *slipreader.Document) (*Party, *Party) {
	lines := doc.RawLines
	feeIdx := -1
	senderAcctIdx := -1
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if feeIdx < 0 && strings.Contains(line, "ค่าธรรมเนียม") {
			feeIdx = i
			continue
		}
		if feeIdx >= 0 && looksLikeMaskedAccount(line) {
			senderAcctIdx = i
			break
		}
	}
	if feeIdx < 0 || senderAcctIdx < 0 {
		return nil, nil
	}

	var sender *Party
	for i := feeIdx + 1; i < senderAcctIdx; i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || isRoleMarker(line) || isMetadataHeader(line) || isBankLabel(line) {
			continue
		}
		if partyNameCandidate(line) {
			sender = partyFromName(line)
			sender.BankCode = "ttb"
			sender.AccountMasked = strings.TrimSpace(lines[senderAcctIdx])
			break
		}
	}

	var recipient *Party
	if strings.TrimSpace(doc.Counterparty) != "" {
		recipient = &Party{
			Name:       strings.TrimSpace(doc.Counterparty),
			Confidence: string(doc.Confidence.Counterparty),
			Complete:   doc.Confidence.Counterparty == slipreader.LevelHigh,
		}
		for j := senderAcctIdx + 1; j < len(lines); j++ {
			line := strings.TrimSpace(lines[j])
			if strings.HasPrefix(line, "รหัสอ้างอิง") {
				break
			}
			if recipient.BankCode == "" {
				if code := bankCodeForLine(line); code != "" {
					recipient.BankCode = code
				}
			}
			if recipient.AccountMasked == "" && looksLikeMaskedAccount(line) {
				recipient.AccountMasked = line
			}
		}
	}
	return sender, recipient
}

func looksLikeMaskedAccount(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || !strings.ContainsAny(s, "xX*") {
		return false
	}
	digits := 0
	for _, r := range s {
		switch {
		case unicode.IsDigit(r):
			digits++
		case r == 'x' || r == 'X' || r == '*' || r == '-' || r == ' ':
			continue
		default:
			return false
		}
	}
	return digits >= 3 && len(s) >= 7
}

func looksLikeDateLine(s string) bool {
	return strings.Contains(s, "น.") || strings.Contains(s, ":")
}

func isSevenElevenOrderList(lines []string) bool {
	hasHeader := false
	hasListMarker := false
	hasSingleReceiptMarker := false
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.Contains(line, "รายการสั่งซื้อที่ร้านและ 7Delivery") {
			hasHeader = true
		}
		if strings.Contains(line, "หมดเวลาขอใบกำกับภาษ") ||
			strings.Contains(line, "เลือกทั้งหมด") ||
			strings.Contains(line, "เลือกขอใบกำกับ") ||
			strings.Contains(line, "เลือก 0 รายการ") {
			hasListMarker = true
		}
		if strings.Contains(line, "ยอดสุทธิ") || strings.Contains(line, "รายการสินค้า") || strings.Contains(line, "ใบเสร็จรับเงิน") {
			hasSingleReceiptMarker = true
		}
	}
	return hasHeader && hasListMarker && !hasSingleReceiptMarker
}

func roleBlock(lines []string, label, opposite string) []string {
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == label {
			if start >= 0 {
				return nil
			}
			start = i + 1
		}
	}
	if start < 0 {
		return nil
	}
	for end := start; end < len(lines); end++ {
		line := strings.TrimSpace(lines[end])
		if line == opposite || isMetadataHeader(line) {
			return lines[start:end]
		}
	}
	return lines[start:]
}

func parsePartyBlock(block []string) *Party {
	if len(block) == 0 {
		return nil
	}
	var names []string
	bankCodes := make(map[string]struct{})
	accountSuffix := ""
	accountMasked := ""
	for i, raw := range block {
		line := strings.TrimSpace(raw)
		if line == "" || isRoleMarker(line) {
			continue
		}
		if code := bankCodeForLine(line); code != "" {
			bankCodes[code] = struct{}{}
			continue
		}
		if isBankLabel(line) {
			continue
		}
		if suffix := labeledAccountSuffix(block, i); suffix != "" {
			accountSuffix = suffix
			continue
		}
		if looksLikeMaskedAccount(line) {
			if accountMasked == "" {
				accountMasked = line
			}
			continue
		}
		if partyNameCandidate(line) {
			names = append(names, line)
		}
	}
	if len(names) != 1 {
		return nil
	}
	party := partyFromName(names[0])
	if len(bankCodes) == 1 {
		for code := range bankCodes {
			party.BankCode = code
		}
	}
	party.AccountSuffix = accountSuffix
	party.AccountMasked = accountMasked
	return party
}

func partyNameCandidate(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || isRoleMarker(s) || isMetadataHeader(s) || isBankLabel(s) {
		return false
	}
	if strings.Contains(strings.ToLower(s), "thb") {
		return false
	}
	digits := 0
	hasLetter := false
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits++
		}
		if unicode.IsLetter(r) {
			hasLetter = true
		}
	}
	return hasLetter && digits < 2
}

func isRoleMarker(s string) bool {
	trimmed := strings.TrimSpace(s)
	switch trimmed {
	case "B", "D", "K", "K+", "P", "ผู้ส่ง", "ผู้รับ", "จาก", "ไปที่", "ไปยัง", "พร้อมเพย์":
		return true
	}
	switch strings.ToLower(trimmed) {
	case "ttb", "utb", "make real change", "promptpay", "prompt pay":
		return true
	default:
		return false
	}
}

func isMetadataHeader(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, accountLabel := range []string{"เลขที่บัญชี", "บัญชีผู้โอน", "บัญชีผู้รับ", "บัญชีต้นทาง", "บัญชีปลายทาง"} {
		if strings.HasPrefix(lower, accountLabel) {
			return false
		}
	}
	for _, marker := range []string{
		"วันที่", "date", "เวลา", "จำนวนเงิน", "amount", "ยอด", "โอนเงิน", "ชำระเงิน", "เลขที่", "หมายเลข",
		"อ้างอิง", "reference", "ref", "ค่าธรรมเนียม", "ค่าบริการ", "fee", "บันทึก", "หมายเหตุ", "memo",
		"รายการสำเร็จ", "โอนสำเร็จ", "สำเร็จ", "success", "สแกน", "ตรวจสอบ", "qr", "thb",
	} {
		if strings.HasPrefix(lower, marker) {
			return true
		}
	}
	return false
}

func isBankLabel(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	return strings.Contains(lower, "ธนาคาร") || strings.HasPrefix(lower, "ธ.") ||
		strings.Contains(lower, "bangkok bank") || strings.Contains(lower, "kasikornbank") ||
		strings.Contains(lower, "siam commercial") || strings.Contains(lower, "krung thai") ||
		strings.Contains(lower, "tmbthanachart") || strings.Contains(lower, "uob")
}

func bankCodeForLine(s string) string {
	lower := strings.ToLower(strings.TrimSpace(s))
	mappings := []struct {
		code    string
		markers []string
	}{
		{"bbl", []string{"ธนาคารกรุงเทพ", "ธ.กรุงเทพ", "bangkok bank"}},
		{"kbank", []string{"ธนาคารกสิกรไทย", "ธ.กสิกรไทย", "กสิกรไทย", "kasikornbank"}},
		{"scb", []string{"ธนาคารไทยพาณิชย์", "ธ.ไทยพาณิชย์", "ไทยพาณิชย์", "siam commercial bank"}},
		{"ktb", []string{"ธนาคารกรุงไทย", "ธ.กรุงไทย", "กรุงไทย", "krung thai bank"}},
		{"ttb", []string{"ธนาคารทหารไทยธนชาต", "ธ.ทหารไทยธนชาต", "ทีทีบี", "tmbthanachart"}},
		{"bay", []string{"ธนาคารกรุงศรีอยุธยา", "ธ.กรุงศรีอยุธยา", "กรุงศรีอยุธยา", "krungsri"}},
		{"gsb", []string{"ธนาคารออมสิน", "ธ.ออมสิน", "ออมสิน", "government savings bank"}},
		{"uob", []string{"ธนาคารยูโอบี", "ธ.ยูโอบี", "ยูโอบี", "united overseas bank"}},
		{"kkp", []string{"ธนาคารเกียรตินาคินภัทร", "ธ.เกียรตินาคินภัทร", "เกียรตินาคินภัทร", "kiatnakin phatra"}},
	}
	match := ""
	for _, mapping := range mappings {
		for _, marker := range mapping.markers {
			if strings.Contains(lower, marker) {
				if match != "" && match != mapping.code {
					return ""
				}
				match = mapping.code
				break
			}
		}
	}
	return match
}

func labeledAccountSuffix(block []string, index int) string {
	line := strings.TrimSpace(block[index])
	labels := []string{"เลขที่บัญชี", "บัญชีผู้โอน", "บัญชีผู้รับ", "บัญชีต้นทาง", "บัญชีปลายทาง"}
	value := ""
	matchedLabel := false
	for _, label := range labels {
		if strings.HasPrefix(line, label) {
			matchedLabel = true
			value = strings.TrimLeft(strings.TrimSpace(strings.TrimPrefix(line, label)), ":： -")
			break
		}
	}
	if value == "" {
		if !matchedLabel && line != "บัญชี" {
			return ""
		}
		for _, next := range block[index+1:] {
			next = strings.TrimSpace(next)
			if next != "" {
				value = next
				break
			}
		}
	}
	if value == "" || strings.ContainsAny(value, "*xX•…") {
		return ""
	}
	digits := make([]rune, 0, len(value))
	for _, r := range value {
		if unicode.IsDigit(r) {
			digits = append(digits, r)
		} else if r != '-' && r != ' ' {
			return ""
		}
	}
	if len(digits) < 8 || len(digits) > 16 {
		return ""
	}
	return string(digits[len(digits)-4:])
}

func completeName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 120 {
		return false
	}
	lower := strings.ToLower(name)
	for _, marker := range []string{"*", "•", "…", "...", "xxx"} {
		if strings.Contains(lower, marker) {
			return false
		}
	}
	namePart := stripHonorific(name)
	fields := strings.Fields(namePart)
	if len(fields) < 2 {
		return false
	}
	for _, field := range fields {
		if len([]rune(field)) < 2 {
			return false
		}
		hasLetter := false
		for _, r := range field {
			if unicode.IsLetter(r) {
				hasLetter = true
				break
			}
		}
		if !hasLetter {
			return false
		}
	}
	lowerPart := strings.ToLower(namePart)
	if strings.Contains(lowerPart, "xx") {
		return false
	}
	for _, token := range strings.FieldsFunc(lowerPart, func(r rune) bool {
		return isNameSeparator(r)
	}) {
		if token == "x" {
			return false
		}
	}
	for _, r := range namePart {
		if unicode.IsLetter(r) || unicode.IsMark(r) || isNameSeparator(r) {
			continue
		}
		return false
	}
	return true
}

func isNameSeparator(r rune) bool {
	return unicode.IsSpace(r) || r == '-' || r == '‐' || r == '‑' || r == '\'' || r == '’'
}

func stripHonorific(name string) string {
	for _, prefix := range []string{"นางสาว", "นาย", "นาง", "คุณ", "Mr.", "Mrs.", "Ms.", "Miss"} {
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
			return strings.TrimSpace(strings.TrimLeft(name[len(prefix):], " ."))
		}
	}
	return name
}

func partyFromName(name string) *Party {
	complete := completeName(name)
	confidence := "high"
	if !complete {
		confidence = "low"
	}
	return &Party{Name: name, Confidence: confidence, Complete: complete}
}

func normalized(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(norm.NFKC.String(s))), " ")
}

// prepareImageForOCR ย่อภาพขนาดใหญ่เกิน maxOCRDimension (2000px) ก่อนส่งให้ PaddleOCR
// เพื่อลดโอกาส OOM และ timeout จากภาพถ่ายกล้องมือถือความละเอียดสูง
func prepareImageForOCR(data []byte) []byte {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (cfg.Width <= maxOCRDimension && cfg.Height <= maxOCRDimension) {
		return data
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data
	}
	bounds := src.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return data
	}
	dstW, dstH := srcW, srcH
	if srcW >= srcH {
		dstW = maxOCRDimension
		dstH = max(1, srcH*maxOCRDimension/srcW)
	} else {
		dstH = maxOCRDimension
		dstW = max(1, srcW*maxOCRDimension/srcH)
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy := bounds.Min.Y + y*srcH/dstH
		for x := 0; x < dstW; x++ {
			sx := bounds.Min.X + x*srcW/dstW
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 90}); err != nil {
		return data
	}
	return out.Bytes()
}

// ValidateInternalPaddleURL ตรวจ URL ของบริการ PaddleOCR สำหรับ cmd/api (รองรับ loopback หรือ service name ภายใน เช่น http://paddle:8866)
func ValidateInternalPaddleURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("Paddle URL must be a valid HTTP/HTTPS URL without credentials or query")
	}
	host := u.Hostname()
	if host == "" {
		return errors.New("Paddle URL must include a host")
	}
	if port := u.Port(); port != "" {
		portNumber, portErr := strconv.Atoi(port)
		if portErr != nil || portNumber < 1 || portNumber > 65535 {
			return errors.New("Paddle URL has invalid port")
		}
	}
	return nil
}

func NewPaddleReader(baseURL string) Reader {
	client := ocr.NewPaddle(baseURL)
	client.Client = &http.Client{
		Timeout:       ocrTimeout,
		Transport:     boundedTransport{base: &http.Transport{Proxy: nil}},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return slipreader.New(client)
}

func ValidatePaddleURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("Paddle URL must be a loopback HTTP authority")
	}
	host, port, ok := strings.Cut(u.Host, ":")
	portNumber, portErr := strconv.Atoi(port)
	if !ok || portErr != nil || portNumber < 1 || portNumber > 65535 {
		return errors.New("Paddle URL must include a port")
	}
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return errors.New("Paddle URL must use a loopback IP address")
	}
	return nil
}

type boundedTransport struct{ base http.RoundTripper }

func (t boundedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20+1))
	_ = resp.Body.Close()
	if readErr != nil {
		return nil, readErr
	}
	if len(data) > 8<<20 {
		return nil, fmt.Errorf("ocr response exceeded limit")
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	resp.ContentLength = int64(len(data))
	return resp, nil
}
