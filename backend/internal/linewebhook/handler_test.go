package linewebhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	slipreader "github.com/Muegoo/slip-reader"
)

type fakeReader struct {
	doc *slipreader.Document
	err error
}

func (f *fakeReader) Read(_ context.Context, _ []byte) (*slipreader.Document, error) {
	return f.doc, f.err
}

func signBody(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func sampleJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(0, 0, color.RGBA{R: 20, G: 120, B: 60, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWebhookRejectsInvalidSignature(t *testing.T) {
	h := NewHandler(Config{ChannelSecret: "sec-123", AccessToken: "tok-123"})
	req := httptest.NewRequest(http.MethodPost, "/webhooks/line", strings.NewReader(`{"events":[]}`))
	req.Header.Set("X-Line-Signature", "invalid-sig")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d; want 401", rec.Code)
	}
}

func TestWebhookRepliesGreenYellowRedFlexMessages(t *testing.T) {
	const secret = "test-channel-secret"
	jpegBytes := sampleJPEG(t)

	cases := []struct {
		name      string
		reader    *fakeReader
		wantColor string
		wantBadge string
		wantText  string
	}{
		{
			name: "green complete slip",
			reader: &fakeReader{
				doc: &slipreader.Document{
					Type:         slipreader.DocTypeTransfer,
					Issuer:       slipreader.Issuer("kbank"),
					AmountSatang: 25050,
					OccurredAt:   time.Date(2026, 12, 1, 5, 30, 0, 0, time.UTC),
					Counterparty: "นาย สมชาย ใจดี",
					Ref:          "REF-GREEN-01",
					RawLines: []string{
						"SECRET_RAW_LINE",
						"จาก", "นางสาว มีนา รักออม", "กสิกรไทย",
						"ไปยัง", "นาย สมชาย ใจดี", "ไทยพาณิชย์",
					},
					Confidence: slipreader.Confidence{
						Amount:       slipreader.LevelHigh,
						Counterparty: slipreader.LevelHigh,
						OccurredAt:   slipreader.LevelHigh,
					},
				},
			},
			wantColor: ColorGreen,
			wantBadge: "ข้อมูลครบถ้วน",
			wantText:  "฿250.50",
		},
		{
			name: "yellow incomplete slip missing date",
			reader: &fakeReader{
				doc: &slipreader.Document{
					Type:         slipreader.DocType("payment"),
					Issuer:       slipreader.Issuer("7eleven"),
					AmountSatang: 8900,
					Counterparty: "7-Eleven",
					Confidence: slipreader.Confidence{
						Amount:       slipreader.LevelHigh,
						Counterparty: slipreader.LevelHigh,
						OccurredAt:   slipreader.LevelMissing,
					},
				},
			},
			wantColor: ColorYellow,
			wantBadge: "ข้อมูลไม่ครบ",
			wantText:  "฿89.00",
		},
		{
			name:      "red unreadable slip when OCR fails",
			reader:    &fakeReader{err: errors.New("upstream paddle timeout")},
			wantColor: ColorRed,
			wantBadge: "ตรวจสอบไม่ได้",
			wantText:  "ไม่สามารถตรวจสอบรูปภาพนี้ได้",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var replyRaw string
			lineAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v2/bot/message/msg-1/content" {
					w.Header().Set("Content-Type", "image/jpeg")
					_, _ = w.Write(jpegBytes)
					return
				}
				if r.URL.Path == "/v2/bot/message/reply" {
					b, _ := io.ReadAll(r.Body)
					replyRaw = string(b)
					w.WriteHeader(http.StatusOK)
					return
				}
				http.NotFound(w, r)
			}))
			defer lineAPI.Close()

			h := NewHandler(Config{
				ChannelSecret: secret,
				AccessToken:   "tok-abc",
				LiffID:        "123456-AbCd",
				Reader:        tc.reader,
				APIBase:       lineAPI.URL,
				DataAPIBase:   lineAPI.URL,
			})

			eventBody, _ := json.Marshal(map[string]any{
				"events": []map[string]any{
					{
						"type":       "message",
						"replyToken": "reply-tok-1",
						"source":     map[string]string{"userId": "U-user-1"},
						"message":    map[string]string{"id": "msg-1", "type": "image"},
					},
				},
			})

			req := httptest.NewRequest(http.MethodPost, "/webhooks/line", bytes.NewReader(eventBody))
			req.Header.Set("X-Line-Signature", signBody(secret, eventBody))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("webhook status=%d body=%s; want 200", rec.Code, rec.Body.String())
			}
			for _, want := range []string{`"type":"flex"`, tc.wantColor, tc.wantBadge, tc.wantText, "https://liff.line.me/123456-AbCd"} {
				if !strings.Contains(replyRaw, want) {
					t.Errorf("Flex reply missing %q\ngot: %s", want, replyRaw)
				}
			}
			if strings.Contains(replyRaw, "SECRET_RAW_LINE") || strings.Contains(replyRaw, "upstream paddle timeout") {
				t.Fatalf("internal OCR error or raw line leaked into Flex reply: %s", replyRaw)
			}
		})
	}
}
