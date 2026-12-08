// Package linewebhook รับ Webhook จาก LINE Messaging API เมื่อผู้ใช้ส่งรูปสลิปเข้าแชท OA
// ตรวจลายเซ็น X-Line-Signature (HMAC-SHA256) ดาวน์โหลดรูป อ่านด้วย OCR/AI และตอบกลับด้วย Flex Message
package linewebhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/Muegoo/keptang/backend/internal/slippreview"
)

const (
	defaultAPIBase     = "https://api.line.me"
	defaultDataAPIBase = "https://api-data.line.me"
	maxWebhookBody     = 1 << 20  // 1 MiB
	maxImageBytes      = 10 << 20 // 10 MiB

	ColorGreen  = "#16A34A" // ข้อมูลครบถ้วน
	ColorYellow = "#D97706" // ข้อมูลไม่ครบ
	ColorRed    = "#DC2626" // ตรวจสอบไม่ได้
)

type Status string

const (
	StatusComplete   Status = "complete"
	StatusIncomplete Status = "incomplete"
	StatusUnreadable Status = "unreadable"
)

type Config struct {
	ChannelSecret string
	AccessToken   string
	LiffID        string
	Reader        slippreview.Reader
	APIBase       string
	DataAPIBase   string
	Client        *http.Client
}

type Handler struct {
	secret      string
	accessToken string
	liffURL     string
	reader      slippreview.Reader
	apiBase     string
	dataAPIBase string
	client      *http.Client
}

func NewHandler(cfg Config) *Handler {
	apiBase := strings.TrimRight(cfg.APIBase, "/")
	if apiBase == "" {
		apiBase = defaultAPIBase
	}
	dataAPIBase := strings.TrimRight(cfg.DataAPIBase, "/")
	if dataAPIBase == "" {
		dataAPIBase = defaultDataAPIBase
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	liffURL := ""
	if id := strings.TrimSpace(cfg.LiffID); id != "" {
		liffURL = "https://liff.line.me/" + id
	}
	return &Handler{
		secret:      strings.TrimSpace(cfg.ChannelSecret),
		accessToken: strings.TrimSpace(cfg.AccessToken),
		liffURL:     liffURL,
		reader:      cfg.Reader,
		apiBase:     apiBase,
		dataAPIBase: dataAPIBase,
		client:      client,
	}
}

type webhookBody struct {
	Events []webhookEvent `json:"events"`
}

type webhookEvent struct {
	Type       string `json:"type"`
	ReplyToken string `json:"replyToken"`
	Source     struct {
		UserID string `json:"userId"`
	} `json:"source"`
	Message struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	} `json:"message"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.secret == "" || h.accessToken == "" {
		http.Error(w, `{"error":"LINE webhook ยังไม่ได้ตั้งค่า"}`, http.StatusServiceUnavailable)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody+1))
	if err != nil || len(body) > maxWebhookBody {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"อ่านข้อมูล webhook ไม่ได้"}`))
		return
	}
	if !verifySignature(h.secret, body, r.Header.Get("X-Line-Signature")) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"ลายเซ็น X-Line-Signature ไม่ถูกต้อง"}`))
		return
	}

	var payload webhookBody
	if err := json.Unmarshal(body, &payload); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"รูปแบบ JSON ไม่ถูกต้อง"}`))
		return
	}

	for _, ev := range payload.Events {
		if ev.Type != "message" || ev.Message.Type != "image" || ev.ReplyToken == "" {
			continue
		}
		flex := h.processImageEvent(r.Context(), ev.Message.ID)
		if err := h.replyFlex(r.Context(), ev.ReplyToken, flex); err != nil {
			log.Printf("linewebhook: ส่ง Flex Message ไม่สำเร็จ: %v", err)
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func verifySignature(secret string, body []byte, headerSig string) bool {
	if secret == "" || headerSig == "" {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(headerSig))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return hmac.Equal(mac.Sum(nil), decoded)
}

func (h *Handler) processImageEvent(ctx context.Context, messageID string) map[string]any {
	imgBytes, err := h.fetchImageContent(ctx, messageID)
	if err != nil {
		log.Printf("linewebhook: โหลดรูป %s ไม่สำเร็จ: %v", messageID, err)
		return BuildSlipFlexMessage(nil, StatusUnreadable, "ไม่สามารถดาวน์โหลดรูปภาพได้", h.liffURL)
	}
	res, err := slippreview.AnalyzeImage(ctx, h.reader, imgBytes)
	if err != nil {
		log.Printf("linewebhook: อ่านสลิป %s ไม่สำเร็จ: %v", messageID, err)
		return BuildSlipFlexMessage(nil, StatusUnreadable, "ไม่สามารถตรวจสอบรูปภาพนี้ได้ กรุณาส่งภาพสลิปที่ชัดเจนหรือกรอกเองในแอป", h.liffURL)
	}
	st := ClassifyResult(res)
	return BuildSlipFlexMessage(res, st, "", h.liffURL)
}

func (h *Handler) fetchImageContent(ctx context.Context, messageID string) ([]byte, error) {
	url := fmt.Sprintf("%s/v2/bot/message/%s/content", h.dataAPIBase, messageID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+h.accessToken)
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LINE content API returned %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImageBytes {
		return nil, fmt.Errorf("image exceeds 10 MiB limit")
	}
	return data, nil
}

func (h *Handler) replyFlex(ctx context.Context, replyToken string, flexMessage map[string]any) error {
	reqPayload := map[string]any{
		"replyToken": replyToken,
		"messages":   []any{flexMessage},
	}
	encoded, err := json.Marshal(reqPayload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.apiBase+"/v2/bot/message/reply", bytes.NewReader(encoded))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+h.accessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("LINE reply API returned %d", resp.StatusCode)
	}
	return nil
}

// ClassifyResult แบ่งระดับความสมบูรณ์ของผลอ่านสลิปเป็น 3 ระดับ (เขียว / เหลือง / แดง)
func ClassifyResult(res *slippreview.ReadResult) Status {
	if res == nil {
		return StatusUnreadable
	}
	amountSatang, err := strconv.ParseInt(res.Document.AmountSatang, 10, 64)
	hasAmount := err == nil && amountSatang > 0
	hasCounterparty := strings.TrimSpace(res.Document.Counterparty) != ""
	hasDate := res.Document.OccurredAt != nil && strings.TrimSpace(*res.Document.OccurredAt) != ""

	if !hasAmount && !hasCounterparty && !hasDate {
		return StatusUnreadable
	}
	if len(res.ReviewReasons) == 0 && hasAmount && hasDate {
		return StatusComplete
	}
	return StatusIncomplete
}

// BuildSlipFlexMessage สร้าง LINE Flex Message (Bubble) พร้อมแถบสีด้านบนบ่งบอกความสมบูรณ์ของข้อมูล
func BuildSlipFlexMessage(res *slippreview.ReadResult, st Status, errorHint, liffURL string) map[string]any {
	barColor := ColorRed
	badgeText := "ตรวจสอบไม่ได้"
	altText := "Keptang: ไม่สามารถตรวจสอบสลิปนี้ได้"
	switch st {
	case StatusComplete:
		barColor = ColorGreen
		badgeText = "ข้อมูลครบถ้วน"
		altText = "Keptang: ตรวจสลิปสำเร็จ (ข้อมูลครบถ้วน)"
	case StatusIncomplete:
		barColor = ColorYellow
		badgeText = "ข้อมูลไม่ครบ — กรุณาตรวจสอบ"
		altText = "Keptang: ตรวจสลิปได้บางส่วน (ข้อมูลไม่ครบ)"
	}

	bodyContents := make([]any, 0, 8)
	if st == StatusUnreadable || res == nil {
		msg := errorHint
		if msg == "" {
			msg = "ไม่พบข้อมูลสลิปในรูปภาพนี้ กรุณาส่งภาพสลิปที่ชัดเจนหรือบันทึกรายการด้วยตนเอง"
		}
		bodyContents = append(bodyContents, map[string]any{
			"type": "text", "text": msg, "size": "sm", "color": "#4B5563", "wrap": true,
		})
	} else {
		amountText := "ไม่พบจำนวนเงิน"
		if satang, err := strconv.ParseInt(res.Document.AmountSatang, 10, 64); err == nil && satang > 0 {
			amountText = "฿" + money.Satang(satang).String()
		}
		bodyContents = append(bodyContents, map[string]any{
			"type": "text", "text": amountText, "weight": "bold", "size": "xxl", "color": "#111827",
		})
		bodyContents = append(bodyContents,
			detailRow("ธนาคาร/ผู้ออก", strings.ToUpper(emptyDash(res.Document.Issuer))),
			detailRow("คู่รายการ", emptyDash(res.Document.Counterparty)),
			detailRow("วันที่/เวลา", formatThaiTime(res.Document.OccurredAt)),
			detailRow("เลขอ้างอิง", emptyDash(res.Document.Reference)),
		)
		if res.Parties.Sender != nil && res.Parties.Sender.Name != "" {
			bodyContents = append(bodyContents, detailRow("ผู้โอน", res.Parties.Sender.Name))
		}
		if res.Parties.Recipient != nil && res.Parties.Recipient.Name != "" {
			bodyContents = append(bodyContents, detailRow("ผู้รับ", res.Parties.Recipient.Name))
		}
		if len(res.ReviewReasons) > 0 {
			bodyContents = append(bodyContents, map[string]any{
				"type": "separator", "margin": "md",
			}, map[string]any{
				"type": "text", "text": "จุดที่ควรตรวจ: " + formatReasons(res.ReviewReasons),
				"size": "xs", "color": ColorYellow, "wrap": true, "margin": "md",
			})
		}
	}

	bubble := map[string]any{
		"type": "bubble",
		"header": map[string]any{
			"type":            "box",
			"layout":          "vertical",
			"backgroundColor": barColor,
			"paddingAll":      "12px",
			"contents": []any{
				map[string]any{
					"type":   "text",
					"text":   badgeText,
					"color":  "#FFFFFF",
					"weight": "bold",
					"size":   "sm",
				},
			},
		},
		"body": map[string]any{
			"type":     "box",
			"layout":   "vertical",
			"spacing":  "sm",
			"contents": bodyContents,
		},
	}

	if liffURL != "" {
		label := "เปิดดูและบันทึกใน Keptang"
		if st == StatusIncomplete {
			label = "ตรวจสอบและแก้ไขใน Keptang"
		} else if st == StatusUnreadable {
			label = "กรอกรายการเองใน Keptang"
		}
		bubble["footer"] = map[string]any{
			"type":   "box",
			"layout": "vertical",
			"contents": []any{
				map[string]any{
					"type":  "button",
					"style": "primary",
					"color": barColor,
					"action": map[string]any{
						"type":  "uri",
						"label": label,
						"uri":   liffURL,
					},
				},
			},
		}
	}

	return map[string]any{
		"type":     "flex",
		"altText":  altText,
		"contents": bubble,
	}
}

func detailRow(label, value string) map[string]any {
	return map[string]any{
		"type":   "box",
		"layout": "baseline",
		"spacing": "sm",
		"contents": []any{
			map[string]any{"type": "text", "text": label, "color": "#6B7280", "size": "xs", "flex": 2},
			map[string]any{"type": "text", "text": value, "color": "#111827", "size": "xs", "flex": 4, "wrap": true},
		},
	}
}

func emptyDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return strings.TrimSpace(s)
}

func formatThaiTime(raw *string) string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return "-"
	}
	ts, err := time.Parse(time.RFC3339, strings.TrimSpace(*raw))
	if err != nil {
		return *raw
	}
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		loc = time.FixedZone("ICT", 7*3600)
	}
	return ts.In(loc).Format("02/01/2006 15:04")
}

func formatReasons(reasons []string) string {
	labels := map[string]string{
		"amount_needs_review":       "จำนวนเงิน",
		"counterparty_needs_review": "ชื่อคู่รายการ/ผู้รับ",
		"sender_needs_review":       "ชื่อผู้โอน",
		"date_needs_review":         "วันที่/เวลา",
	}
	out := make([]string, 0, len(reasons))
	for _, r := range reasons {
		if label, ok := labels[r]; ok {
			out = append(out, label)
		} else {
			out = append(out, r)
		}
	}
	return strings.Join(out, ", ")
}
