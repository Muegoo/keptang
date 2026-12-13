package slippreview

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	slipreader "github.com/Muegoo/slip-reader"
)

type fakeReader struct {
	read func(context.Context, []byte) (*slipreader.Document, error)
}

func (f fakeReader) Read(ctx context.Context, data []byte) (*slipreader.Document, error) {
	return f.read(ctx, data)
}

func TestReadReturnsStructuredResultAndDoesNotExposeRawLines(t *testing.T) {
	imageBytes := pngBytes(t, 2, 3)
	server := New(fakeReader{read: func(_ context.Context, got []byte) (*slipreader.Document, error) {
		if !bytes.Equal(got, imageBytes) {
			t.Fatalf("reader got unexpected image bytes")
		}
		return &slipreader.Document{
			Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerBBL,
			AmountSatang: 19900, OccurredAt: time.Date(2026, 5, 29, 9, 28, 0, 0, time.FixedZone("ICT", 7*3600)),
			Counterparty: "ร้านทดสอบ OCR", Ref: "private-ref", RawLines: []string{"private OCR text"},
			Confidence: slipreader.Confidence{Amount: slipreader.LevelHigh, Counterparty: slipreader.LevelHigh, OccurredAt: slipreader.LevelHigh},
		}, nil
	}})
	httpResponse := postImage(t, server, imageBytes, "slip-private.png", AllowedOrigin, AllowedHost)
	if httpResponse.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", httpResponse.Code, httpResponse.Body.String())
	}
	if httpResponse.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("response must not be cached")
	}
	var got response
	if err := json.Unmarshal(httpResponse.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Document.AmountSatang != "19900" || got.Document.OccurredAt == nil || *got.Document.OccurredAt != "2026-05-29T09:28:00+07:00" {
		t.Fatalf("unexpected mapped document: %+v", got.Document)
	}
	if got.ReferenceTrusted || strings.Contains(httpResponse.Body.String(), "private OCR text") || strings.Contains(httpResponse.Body.String(), "slip-private.png") {
		t.Fatal("response leaked private OCR data or trusted the reference")
	}
}

func TestOriginAndHostAreExact(t *testing.T) {
	server := New(fakeReader{read: func(context.Context, []byte) (*slipreader.Document, error) { return &slipreader.Document{}, nil }})
	for _, tc := range []struct {
		name, origin, host string
		status             int
	}{
		{"missing origin", "", AllowedHost, http.StatusForbidden},
		{"null origin", "null", AllowedHost, http.StatusForbidden},
		{"wrong origin", "http://localhost:5174", AllowedHost, http.StatusForbidden},
		{"wrong host", AllowedOrigin, "localhost:8867", http.StatusMisdirectedRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := postImage(t, server, pngBytes(t, 1, 1), "x.png", tc.origin, tc.host)
			if response.Code != tc.status {
				t.Fatalf("status=%d want=%d", response.Code, tc.status)
			}
			if strings.Contains(response.Body.String(), "raw") {
				t.Fatal("unexpected response body")
			}
		})
	}
}

func TestOptionsOnlyAllowsConfiguredOrigin(t *testing.T) {
	server := New(fakeReader{read: func(context.Context, []byte) (*slipreader.Document, error) { return nil, nil }})
	request := httptest.NewRequest(http.MethodOptions, "/read", nil)
	request.Host = AllowedHost
	request.Header.Set("Origin", AllowedOrigin)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != AllowedOrigin || response.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("unexpected preflight response: %d %v", response.Code, response.Header())
	}
}

func TestUploadRejectsWrongPartAndAdditionalPart(t *testing.T) {
	server := New(fakeReader{read: func(context.Context, []byte) (*slipreader.Document, error) { return &slipreader.Document{}, nil }})
	for _, tc := range []struct {
		name       string
		fieldNames []string
		want       int
	}{
		{"wrong field", []string{"other"}, http.StatusBadRequest},
		{"extra part", []string{"file", "extra"}, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, contentType := multipartBody(t, tc.fieldNames, pngBytes(t, 1, 1))
			request := httptest.NewRequest(http.MethodPost, "/read", body)
			request.Host = AllowedHost
			request.Header.Set("Origin", AllowedOrigin)
			request.Header.Set("Content-Type", contentType)
			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)
			if response.Code != tc.want {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
		})
	}
}

func TestUploadRejectsLargeUnsupportedAndInvalidImages(t *testing.T) {
	server := New(fakeReader{read: func(context.Context, []byte) (*slipreader.Document, error) { return &slipreader.Document{}, nil }})
	for _, tc := range []struct {
		name   string
		data   []byte
		status int
	}{
		{"oversized file", bytes.Repeat([]byte("x"), maxImageBytes+1), http.StatusRequestEntityTooLarge},
		{"unsupported type", []byte("<svg></svg>"), http.StatusUnsupportedMediaType},
		{"unreadable png", []byte("\x89PNG\r\n\x1a\nnot-an-image"), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := postImage(t, server, tc.data, "file.png", AllowedOrigin, AllowedHost)
			if response.Code != tc.status {
				t.Fatalf("status=%d want=%d", response.Code, tc.status)
			}
		})
	}
}

func TestUploadRejectsTotalBodyOverLimit(t *testing.T) {
	server := New(fakeReader{read: func(context.Context, []byte) (*slipreader.Document, error) { return &slipreader.Document{}, nil }})
	body, contentType := multipartBody(t, []string{"file"}, pngBytes(t, 1, 1))
	body.Write(bytes.Repeat([]byte("x"), maxBodyBytes+1-body.Len()))
	request := httptest.NewRequest(http.MethodPost, "/read", body)
	request.Host = AllowedHost
	request.Header.Set("Origin", AllowedOrigin)
	request.Header.Set("Content-Type", contentType)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge || !strings.Contains(response.Body.String(), "too_large") {
		t.Fatalf("unexpected body limit response: %d %s", response.Code, response.Body.String())
	}
}

func TestImageDecoderMatchesSniffedTypeAndEnforcesDimensions(t *testing.T) {
	if err := validateImage(pngBytes(t, 12001, 1)); !errors.Is(err, errTooLarge) {
		t.Fatalf("dimension error=%v want too large", err)
	}
	if err := validateImage(pngConfigBytes(6000, 6001)); !errors.Is(err, errTooLarge) {
		t.Fatalf("pixel count error=%v want too large", err)
	}
	webp, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEAAUAmJaQAA3AA/v89WAAAAA==")
	if err != nil {
		t.Fatal(err)
	}
	if err := validateImage(webp); err != nil {
		t.Fatalf("valid WebP rejected: %v", err)
	}
}

func TestBusyWhenTwoOCRCallsAreInFlight(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	var calls atomic.Int32
	server := New(fakeReader{read: func(ctx context.Context, _ []byte) (*slipreader.Document, error) {
		calls.Add(1)
		started <- struct{}{}
		select {
		case <-release:
			return &slipreader.Document{}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}})
	for range 2 {
		go func() { _ = postImage(t, server, pngBytes(t, 1, 1), "x.png", AllowedOrigin, AllowedHost) }()
	}
	<-started
	<-started
	response := postImage(t, server, pngBytes(t, 1, 1), "x.png", AllowedOrigin, AllowedHost)
	if response.Code != http.StatusTooManyRequests || response.Header().Get("Retry-After") != "1" || calls.Load() != 2 {
		t.Fatalf("status=%d retry=%q calls=%d", response.Code, response.Header().Get("Retry-After"), calls.Load())
	}
	close(release)
}

func TestTimeoutAndOCRUnavailableAreControlled(t *testing.T) {
	server := New(fakeReader{read: func(ctx context.Context, _ []byte) (*slipreader.Document, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}})
	server.timeout = 10 * time.Millisecond
	response := postImage(t, server, pngBytes(t, 1, 1), "x.png", AllowedOrigin, AllowedHost)
	if response.Code != http.StatusGatewayTimeout || !strings.Contains(response.Body.String(), "ocr_timeout") {
		t.Fatalf("unexpected timeout response: %d %s", response.Code, response.Body.String())
	}
	server = New(fakeReader{read: func(context.Context, []byte) (*slipreader.Document, error) {
		return nil, errors.New("private upstream body")
	}})
	response = postImage(t, server, pngBytes(t, 1, 1), "x.png", AllowedOrigin, AllowedHost)
	if response.Code != http.StatusBadGateway || !strings.Contains(response.Body.String(), "ocr_unavailable") || strings.Contains(response.Body.String(), "private upstream body") {
		t.Fatalf("unexpected OCR error response: %d %s", response.Code, response.Body.String())
	}
}

func TestPaddleHTTPFailureIsHiddenFromClient(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/paddle/ocr" {
			t.Errorf("unexpected upstream path %q", r.URL.Path)
		}
		http.Error(w, "private upstream diagnostic", http.StatusInternalServerError)
	}))
	defer upstream.Close()
	url := strings.Replace(upstream.URL, "http://127.0.0.1:", "http://localhost:", 1) + "/paddle"
	server := New(NewPaddleReader(url))
	response := postImage(t, server, pngBytes(t, 1, 1), "private.png", AllowedOrigin, AllowedHost)
	if response.Code != http.StatusBadGateway || !strings.Contains(response.Body.String(), "ocr_unavailable") || strings.Contains(response.Body.String(), "private upstream diagnostic") {
		t.Fatalf("unexpected upstream failure response: %d %s", response.Code, response.Body.String())
	}
}

func TestReviewReasonsAndPartiesAreConservative(t *testing.T) {
	doc := &slipreader.Document{
		Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerBBL,
		Counterparty: "นาย สมชาย ใจดี", AmountSatang: 100, Confidence: slipreader.Confidence{
			Amount: slipreader.LevelHigh, Counterparty: slipreader.LevelHigh, OccurredAt: slipreader.LevelMissing,
		}, RawLines: []string{"จาก", "D", "นาย สมชาย ใจดี", "012-3-xxx456", "ไปที่", "P", "นาย สมชาย ใจดี", "081-xxx-2222"},
	}
	got := makeResult(doc)
	if got.Parties.Sender == nil || got.Parties.Recipient == nil || !got.Parties.Sender.Complete || got.Parties.Sender.BankCode != "" || got.ReferenceTrusted {
		t.Fatalf("explicit BBL roles not mapped: %+v", got)
	}
	if len(got.ReviewReasons) != 1 || got.ReviewReasons[0] != "date_needs_review" || got.Document.OccurredAt != nil {
		t.Fatalf("unexpected review mapping: %+v", got)
	}
	doc.Issuer = slipreader.IssuerDime
	doc.Counterparty = "นายสมชาย ใจดี"
	doc.RawLines = []string{"จาก", "นายสมชาย ใจดี", "x-1111", "ไปยัง", "นายสมชาย ใจดี", "x-2222"}
	got = makeResult(doc)
	if got.Parties.Sender == nil || got.Parties.Recipient == nil {
		t.Fatalf("explicit Dime roles not mapped: %+v", got.Parties)
	}
	doc.Issuer = slipreader.IssuerKBank
	doc.RawLines = []string{"จาก", "นาย สมชาย ใจดี", "ไปที่", "นาย สมชาย ใจดี"}
	got = makeResult(doc)
	if got.Parties.Sender != nil || got.Parties.Recipient != nil {
		t.Fatalf("unconfirmed KBank roles were inferred: %+v", got.Parties)
	}
	doc.Issuer = slipreader.IssuerBBL
	doc.Counterparty = "นาย สมชาย ใจดี"
	doc.RawLines = []string{"จาก", "นาย ส*** ใจดี", "ไปที่", "นาย สมชาย ใจดี"}
	got = makeResult(doc)
	if got.Parties.Sender == nil || got.Parties.Sender.Complete || got.Parties.Sender.Confidence != "low" || got.Parties.Recipient == nil {
		t.Fatalf("masked sender was not marked for review: %+v", got.Parties)
	}
	if !contains(got.ReviewReasons, "sender_needs_review") {
		t.Fatalf("incomplete parties did not require review: %+v", got.ReviewReasons)
	}
}

func TestPartyBlocksBoundMetadataAndRejectIncompleteOrAmbiguousNames(t *testing.T) {
	for _, header := range []string{"วันที่", "จำนวนเงิน", "เลขที่อ้างอิง", "ค่าธรรมเนียม", "หมายเหตุ", "รายการสำเร็จ", "date", "amount", "ref", "fee", "memo", "success"} {
		doc := &slipreader.Document{
			Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerBBL,
			Counterparty: "นาย สมชาย ใจดี", Confidence: slipreader.Confidence{Counterparty: slipreader.LevelHigh},
			RawLines: []string{"จาก", "D", header, "นาย ผู้รับคนก่อน", "ไปที่", "P", "นาย สมชาย ใจดี"},
		}
		sender, recipient := extractParties(doc)
		if sender != nil || recipient == nil || recipient.Name != doc.Counterparty {
			t.Errorf("metadata %q leaked into a role: sender=%+v recipient=%+v", header, sender, recipient)
		}
	}
	for _, name := range []string{"กฤติน ก.", "กฤตินก.ภา", "นาย สมชาย"} {
		party := parsePartyBlock([]string{name})
		if party == nil || party.Complete || party.Confidence != "low" {
			t.Errorf("truncated name %q should remain review-only: %+v", name, party)
		}
	}
	if party := parsePartyBlock([]string{"นาย สมชาย ใจดี", "นาย สมชาย ใจดี"}); party != nil {
		t.Fatalf("duplicate plausible candidates were guessed: %+v", party)
	}
}

func TestMaskedNameCharactersRequireReview(t *testing.T) {
	for _, name := range []string{"นาย สมชาย ใจXX", "นาย สมชาย ●●●", "นาย สมชาย X ใจดี", "นาย สมชาย X‐X", "นาย สมชาย X‑X", "นาย สมชาย --"} {
		if completeName(name) {
			t.Errorf("masked name %q was accepted as complete", name)
		}
		party := partyFromName(name)
		if party.Complete || party.Confidence != "low" {
			t.Errorf("masked name %q was not marked review-only: %+v", name, party)
		}
		doc := &slipreader.Document{
			Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerBBL,
			Counterparty: "นาย สมชาย ใจดี", Confidence: slipreader.Confidence{Counterparty: slipreader.LevelHigh},
			RawLines: []string{"จาก", name, "ไปที่", "นาย สมชาย ใจดี"},
		}
		got := makeResult(doc)
		if got.Parties.Sender == nil || got.Parties.Sender.Complete || got.Parties.Sender.Confidence != "low" || !contains(got.ReviewReasons, "sender_needs_review") {
			t.Errorf("masked name %q was not represented as a low-confidence sender: %+v", name, got)
		}
	}
	for _, name := range []string{"นางสาว อรทัย ใจดี", "Mr. John O’Connor", "Jean-Luc Picard"} {
		if !completeName(name) {
			t.Errorf("valid full name %q was rejected", name)
		}
	}
}

func TestPartyHintsComeOnlyFromExplicitRoleBlockLines(t *testing.T) {
	doc := &slipreader.Document{
		Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerBBL,
		Counterparty: "นาง สมหญิง รักดี", Confidence: slipreader.Confidence{Counterparty: slipreader.LevelHigh},
		RawLines: []string{
			"จาก", "ธ.กรุงเทพ", "เลขที่บัญชี", "012-3-456789", "นาย สมชาย ใจดี",
			"ไปที่", "P", "ธ.ไทยพาณิชย์", "นาง สมหญิง รักดี", "เลขที่บัญชี: 111-2-345678",
		},
	}
	sender, recipient := extractParties(doc)
	if sender == nil || sender.BankCode != "bbl" || sender.AccountSuffix != "6789" {
		t.Fatalf("explicit sender hints missing: %+v", sender)
	}
	if recipient == nil || recipient.BankCode != "scb" || recipient.AccountSuffix != "5678" {
		t.Fatalf("explicit recipient hints missing: %+v", recipient)
	}
	doc.RawLines = []string{"จาก", "ธ.กรุงเทพ", "นาย สมชาย ใจดี", "เลขที่บัญชี 012-3-xxx456", "ไปที่", "P", "นาง สมหญิง รักดี"}
	sender, _ = extractParties(doc)
	if sender == nil || sender.AccountSuffix != "" {
		t.Fatalf("masked account suffix was exposed: %+v", sender)
	}
}

func TestPaddleURLMustBeLoopback(t *testing.T) {
	for _, raw := range []string{"http://127.0.0.1:8866", "http://localhost:8866/paddle", "https://127.0.0.1:8866", "http://example.com:8866", "http://127.0.0.1:99999", "http://127.0.0.1:8866?x=y"} {
		err := ValidatePaddleURL(raw)
		if (raw == "http://127.0.0.1:8866" || raw == "http://localhost:8866/paddle") && err != nil {
			t.Errorf("valid URL rejected: %v", err)
		}
		if raw != "http://127.0.0.1:8866" && raw != "http://localhost:8866/paddle" && err == nil {
			t.Errorf("unsafe URL accepted: %s", raw)
		}
	}
}

func TestBoundedTransportRejectsOversizedPaddleResponse(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, strings.Repeat("x", (8<<20)+1)) }))
	defer upstream.Close()
	request := httptest.NewRequest(http.MethodGet, upstream.URL, nil)
	_, err := (boundedTransport{base: http.DefaultTransport}).RoundTrip(request)
	if err == nil || !strings.Contains(err.Error(), "exceeded limit") {
		t.Fatalf("expected bounded response error, got %v", err)
	}
}

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 25, G: 80, B: 160, A: 255})
	var output bytes.Buffer
	if err := png.Encode(&output, img); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func pngConfigBytes(width, height int) []byte {
	chunk := make([]byte, 17)
	binary.BigEndian.PutUint32(chunk[0:4], 13)
	copy(chunk[4:8], "IHDR")
	binary.BigEndian.PutUint32(chunk[8:12], uint32(width))
	binary.BigEndian.PutUint32(chunk[12:16], uint32(height))
	chunk[16] = 8
	chunk = append(chunk, 2, 0, 0, 0)
	crc := crc32.ChecksumIEEE(chunk[4:])
	chunk = append(chunk, byte(crc>>24), byte(crc>>16), byte(crc>>8), byte(crc))
	return append([]byte("\x89PNG\r\n\x1a\n"), chunk...)
}

func contains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func multipartBody(t *testing.T, names []string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, name := range names {
		part, err := writer.CreateFormFile(name, "private-filename.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, writer.FormDataContentType()
}

func postImage(t *testing.T, handler http.Handler, data []byte, filename, origin, host string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/read", &body)
	request.Host = host
	request.Header.Set("Origin", origin)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestExtractPartiesForKBankTTBAndBBLLogoNoise(t *testing.T) {
	// BBL with "B" / "D" logo lines and "พร้อมเพย์"
	bblDoc := &slipreader.Document{
		Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerBBL,
		Counterparty: "นาย สมชาย ใจดี", AmountSatang: 3379500,
		Confidence: slipreader.Confidence{Amount: slipreader.LevelHigh, Counterparty: slipreader.LevelHigh, OccurredAt: slipreader.LevelHigh},
		RawLines: []string{
			"Bangkok Bank", "รายการสำเร็จ", "28 ต.ค.69, 12:25", "จำนวนเงิน", "33,795.00THB",
			"จาก", "B", "นายสมชาย", "049-0-xxx007", "ธนาคารกรุงเทพ",
			"ไปที่", "นาย สมชาย ใจดี", "D", "082-xxx-9492", "พร้อมเพย์",
		},
	}
	sender, recipient := extractParties(bblDoc)
	if sender == nil || sender.BankCode != "bbl" || sender.AccountMasked != "049-0-xxx007" {
		t.Fatalf("BBL sender failed: %+v", sender)
	}
	if recipient == nil || recipient.Name != "นาย สมชาย ใจดี" || recipient.AccountMasked != "082-xxx-9492" {
		t.Fatalf("BBL recipient failed: %+v", recipient)
	}

	// KBank without จาก/ไปยัง labels
	kbankDoc := &slipreader.Document{
		Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerKBank,
		Counterparty: "นาย สมหญิง รักดี", AmountSatang: 650000,
		Confidence: slipreader.Confidence{Amount: slipreader.LevelHigh, Counterparty: slipreader.LevelHigh, OccurredAt: slipreader.LevelHigh},
		RawLines: []string{
			"โอนเงินสำเร็จ", "K", "28 ต.ค. 69 13:44 น.",
			"นาย สมชาย ใ", "ธ.กสิกรไทย", "XXX-x-x4412-x",
			"ttb", "นาย สมหญิง รักดี", "Make REAL Change", "ธ.ทหารไทยธนชาต", "XXX-x-x8965-x",
			"จำนวน:", "6,500.00 บาท",
		},
	}
	sender, recipient = extractParties(kbankDoc)
	if sender == nil || sender.BankCode != "kbank" || sender.AccountMasked != "XXX-x-x4412-x" {
		t.Fatalf("KBank sender failed: %+v", sender)
	}
	if recipient == nil || recipient.Name != "นาย สมหญิง รักดี" || recipient.BankCode != "ttb" || recipient.AccountMasked != "XXX-x-x8965-x" {
		t.Fatalf("KBank recipient failed: %+v", recipient)
	}

	// ttb without จาก/ไปยัง labels
	ttbDoc := &slipreader.Document{
		Type: slipreader.DocTypeTransfer, Issuer: slipreader.IssuerTTB,
		Counterparty: "บัตรเครดิต ทีทีบี", AmountSatang: 655311,
		Confidence: slipreader.Confidence{Amount: slipreader.LevelHigh, Counterparty: slipreader.LevelHigh, OccurredAt: slipreader.LevelHigh},
		RawLines: []string{
			"ttb", "จ่ายบิลสำเร็จ", "28 ต.ค. 69, 13:47 น.", "6,553.11", "ค่าธรรมเนียม0.00",
			"นาย สมชาย ใจดี", "ttb", "XXX-X-XX965-1",
			"ttb", "บัตรเครดิต ทีทีบี", "รายละเอียด", "หมายเลขบัตร", "4050-16XX-XXXX-2394",
			"รหัสอ้างอิง: 261028134742514088",
		},
	}
	sender, recipient = extractParties(ttbDoc)
	if sender == nil || sender.BankCode != "ttb" || sender.AccountMasked != "XXX-X-XX965-1" {
		t.Fatalf("ttb sender failed: %+v", sender)
	}
	if recipient == nil || recipient.Name != "บัตรเครดิต ทีทีบี" || recipient.AccountMasked != "4050-16XX-XXXX-2394" {
		t.Fatalf("ttb recipient failed: %+v", recipient)
	}
}

func TestSevenElevenOrderHistoryListFlagsReviewReason(t *testing.T) {
	listDoc := &slipreader.Document{
		Type: slipreader.DocTypeReceipt, Issuer: slipreader.IssuerSevenEleven,
		Counterparty: "7-Eleven ถนนจอมทอง", AmountSatang: 0,
		Confidence: slipreader.Confidence{Amount: slipreader.LevelMissing, Counterparty: slipreader.LevelHigh, OccurredAt: slipreader.LevelHigh},
		RawLines: []string{
			"รายการสั่งซื้อที่ร้านและ 7Delivery", "เลือกขอใบกำกับภาษีอิเล็กทรอนิกส์มากกว่า 1 รายการ",
			"สาขา 7-Eleveท ถนนจอมทอง (23473)", "หมดเวลาขอใบกำกับภาษี", "124.00 บาท", "เลือกทั้งหมด",
		},
	}
	got := makeResult(listDoc)
	if !contains(got.ReviewReasons, "multi_order_list_not_single_receipt") {
		t.Fatalf("expected multi_order_list_not_single_receipt, got %+v", got.ReviewReasons)
	}

	singleDoc := &slipreader.Document{
		Type: slipreader.DocTypeReceipt, Issuer: slipreader.IssuerSevenEleven,
		Counterparty: "7-Eleven ชุมชนจอมทอง 13", AmountSatang: 10050,
		Confidence: slipreader.Confidence{Amount: slipreader.LevelHigh, Counterparty: slipreader.LevelHigh, OccurredAt: slipreader.LevelHigh},
		RawLines: []string{
			"รายการสั่งซื้อที่ร้านและ 7Delivery", "รายการสินค้า", "ใบเสร็จรับเงิน/ใบกำกับภาษีอย่างย่อ",
			"ยอดสุทธิ", "5 ชิ้น", "100.50",
		},
	}
	gotSingle := makeResult(singleDoc)
	if contains(gotSingle.ReviewReasons, "multi_order_list_not_single_receipt") {
		t.Fatalf("single receipt should not be flagged as order list: %+v", gotSingle.ReviewReasons)
	}
}
