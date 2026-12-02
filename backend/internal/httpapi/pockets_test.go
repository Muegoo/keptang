package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	slipreader "github.com/Muegoo/slip-reader"
	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/slippreview"
	"github.com/Muegoo/keptang/backend/internal/store"
)

func TestPocketsCRUDAndValidation(t *testing.T) {
	router, _, _ := newTestAPI(t)

	// 1. เปิดหน้าเป้าหมายครั้งแรก — ต้องได้ลิสต์ว่าง
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/pockets", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pockets":[]`) {
		t.Fatalf("initial GET /api/pockets status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. สร้างเป้าหมายไม่ถูกต้อง (target=0 และชื่อว่าง) — ต้องได้ 400
	for _, bad := range []string{
		`{"name":"เงินสำรอง","icon":"shield","color":"blue","saved":"0.00","target":"0.00"}`,
		`{"name":"   ","icon":"shield","color":"blue","saved":"0.00","target":"100.00"}`,
	} {
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/pockets", strings.NewReader(bad)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad pocket payload %s got status=%d; want 400", bad, rec.Code)
		}
	}

	// 3. สร้างเป้าหมายจริง
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/pockets", strings.NewReader(
		`{"name":"เงินสำรอง","icon":"shield","color":"blue","saved":"42500.00","target":"80000.00"}`,
	)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/pockets status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Saved  string `json:"saved"`
		Target string `json:"target"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatalf("decode created pocket: err=%v body=%s", err, rec.Body.String())
	}
	if created.Name != "เงินสำรอง" || created.Saved != "42500.00" || created.Target != "80000.00" {
		t.Fatalf("unexpected created pocket: %+v", created)
	}

	// 4. แก้ไขยอดออมและเป้าหมาย
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/pockets/"+created.ID, strings.NewReader(
		`{"name":"เงินสำรองฉุกเฉิน","icon":"wallet","color":"mint","saved":"50000.50","target":"100000.00"}`,
	)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"saved":"50000.50"`) || !strings.Contains(rec.Body.String(), `"target":"100000.00"`) {
		t.Fatalf("PUT /api/pockets status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 5. ลบเป้าหมายแล้วตรวจว่าหายจากลิสต์
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/pockets/"+created.ID, nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /api/pockets status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/pockets", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pockets":[]`) {
		t.Fatalf("after delete GET /api/pockets status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestPocketsAreIsolatedAcrossUsers(t *testing.T) {
	routerA, _, st := newTestAPI(t)
	userB, err := st.EnsureUserWithDefaults(context.Background(), "U-pocket-other", "ผู้ใช้คนอื่น")
	if err != nil {
		t.Fatalf("create userB: %v", err)
	}
	routerB := NewRouter(Deps{
		Store: st,
		Auth: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), userB)))
			})
		},
	})

	// ผู้ใช้ A สร้างเป้าหมาย
	rec := httptest.NewRecorder()
	routerA.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/pockets", strings.NewReader(
		`{"name":"ทริปญี่ปุ่น","icon":"plane","color":"mint","saved":"10000.00","target":"60000.00"}`,
	)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("userA create pocket status=%d body=%s", rec.Code, rec.Body.String())
	}
	var pocket struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pocket); err != nil {
		t.Fatal(err)
	}

	// ผู้ใช้ B ต้องไม่เห็นเป้าหมายของ A และแก้/ลบต้องได้ 404
	rec = httptest.NewRecorder()
	routerB.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/pockets", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pockets":[]`) {
		t.Fatalf("userB should not see userA pockets: status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	routerB.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/pockets/"+pocket.ID, strings.NewReader(
		`{"name":"แอบแก้","icon":"shield","color":"blue","saved":"0.00","target":"10.00"}`,
	)))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("userB PUT userA pocket status=%d; want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	routerB.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/pockets/"+pocket.ID, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("userB DELETE userA pocket status=%d; want 404", rec.Code)
	}

	// เป้าหมายของ A ต้องยังอยู่ครบ
	rec = httptest.NewRecorder()
	routerA.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/pockets", nil))
	if !strings.Contains(rec.Body.String(), `"ทริปญี่ปุ่น"`) {
		t.Fatalf("userA pocket disappeared: %s", rec.Body.String())
	}
}

func TestSettingsMonthlyBudgetPersistsAndStaysBackwardCompatible(t *testing.T) {
	router, _, _ := newTestAPI(t)

	// 1. บันทึกงบรายเดือนใหม่
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(
		`{"hide_balances":false,"show_decimals":true,"goal":"100000.00","monthly_budget":"32000.00"}`,
	)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"monthly_budget":"32000.00"`) {
		t.Fatalf("PUT settings with budget status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. client รุ่นเก่าส่ง PUT โดยไม่ส่ง monthly_budget — งบเดิมต้องไม่ถูกเขียนทับเป็น 0
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(
		`{"hide_balances":true,"show_decimals":false,"goal":"100000.00"}`,
	)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"monthly_budget":"32000.00"`) {
		t.Fatalf("legacy PUT settings overwrote monthly_budget: status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 3. รีเฟรชหน้า (GET /api/settings) ต้องยังได้งบเดิม
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"monthly_budget":"32000.00"`) {
		t.Fatalf("GET settings missing monthly_budget: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

type fakeSlipReader struct {
	seenImage []byte
	doc       *slipreader.Document
	err       error
}

func (f *fakeSlipReader) Read(_ context.Context, imageBytes []byte) (*slipreader.Document, error) {
	f.seenImage = append([]byte(nil), imageBytes...)
	return f.doc, f.err
}

func makeJPEGBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 40, G: 85, B: 163, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func makeSlipUploadRequest(t *testing.T, imageBytes []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "slip.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(imageBytes); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/slips/read", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestSlipReadReturns503WhenOCRNotConfigured(t *testing.T) {
	router := NewRouter(Deps{
		Auth: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), store.User{LineUserID: "U-slip"})))
			})
		},
		SlipReader: nil,
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, makeSlipUploadRequest(t, makeJPEGBytes(t, 100, 100)))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%s; want 503", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"error":`) {
		t.Fatalf("expected JSON error body, got %s", rec.Body.String())
	}
}

func TestSlipReadRejectsUnauthenticatedUser(t *testing.T) {
	reader := &fakeSlipReader{}
	router := NewRouter(Deps{
		Auth:       nil, // fail-closed
		SlipReader: reader,
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, makeSlipUploadRequest(t, makeJPEGBytes(t, 100, 100)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s; want 401", rec.Code, rec.Body.String())
	}
	if len(reader.seenImage) != 0 {
		t.Fatal("OCR reader must not be called for unauthenticated requests")
	}
}

func TestSlipReadReturnsStructuredResultAndDownscalesLargeImage(t *testing.T) {
	occurred := time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC)
	reader := &fakeSlipReader{
		doc: &slipreader.Document{
			Type:         slipreader.DocTypeTransfer,
			Issuer:       slipreader.Issuer("kbank"),
			AmountSatang: 25050,
			OccurredAt:   occurred,
			Counterparty: "นาย สมชาย ใจดี",
			Ref:          "REF202611150001",
			RawLines: []string{
				"SECRET_RAW_OCR_LINE",
				"จาก",
				"นางสาว มีนา รักออม",
				"กสิกรไทย",
				"ไปยัง",
				"นาย สมชาย ใจดี",
				"ไทยพาณิชย์",
			},
			Confidence: slipreader.Confidence{
				Amount:       slipreader.LevelHigh,
				Counterparty: slipreader.LevelHigh,
				OccurredAt:   slipreader.LevelHigh,
			},
		},
	}

	router := NewRouter(Deps{
		Auth: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), store.User{LineUserID: "U-slip"})))
			})
		},
		SlipReader: reader,
	})

	// ส่งภาพความละเอียดสูงจากกล้องมือถือ (2400x1200) — ระบบต้องย่อให้ด้านยาวไม่เกิน 2000px ก่อนส่ง OCR
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, makeSlipUploadRequest(t, makeJPEGBytes(t, 2400, 1200)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s; want 200", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control=%q; want no-store", rec.Header().Get("Cache-Control"))
	}

	// ตรวจว่าภาพที่ส่งเข้า OCR ถูกย่อเหลือ 2000x1000 แล้วจริง
	cfg, _, err := image.DecodeConfig(bytes.NewReader(reader.seenImage))
	if err != nil {
		t.Fatalf("decode forwarded OCR image: %v", err)
	}
	if cfg.Width != 2000 || cfg.Height != 1000 {
		t.Errorf("forwarded OCR image dimensions=%dx%d; want 2000x1000", cfg.Width, cfg.Height)
	}

	// ตรวจผลลัพธ์: มีข้อมูลครบ, แยกผู้โอน/ผู้รับ KBank ได้, และไม่หลุด RawLines
	body := rec.Body.String()
	for _, want := range []string{`"amount_satang":"25050"`, `"นางสาว มีนา รักออม"`, `"นาย สมชาย ใจดี"`, `"reference_trusted":false`} {
		if !strings.Contains(body, want) {
			t.Errorf("response missing %s: %s", want, body)
		}
	}
	if strings.Contains(body, "SECRET_RAW_OCR_LINE") {
		t.Fatalf("raw OCR lines leaked into response: %s", body)
	}
}

func TestSlipEngineSwitcherRoutesOCRAndWorkersAI(t *testing.T) {
	aiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result": map[string]any{
				"response": `{"type":"payment","issuer":"7eleven","amount_baht":"145.00","occurred_at":"2026-12-01T08:00:00+07:00","recipient_name":"7-Eleven","reference":"INV-711"}`,
			},
		})
	}))
	defer aiSrv.Close()

	ocrReader := &fakeSlipReader{
		doc: &slipreader.Document{
			Type:         slipreader.DocTypeTransfer,
			Issuer:       slipreader.Issuer("bbl"),
			AmountSatang: 50000,
			OccurredAt:   time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC),
			Counterparty: "นาย สมชาย ใจดี",
			Ref:          "BBL-001",
			Confidence: slipreader.Confidence{
				Amount:       slipreader.LevelHigh,
				Counterparty: slipreader.LevelHigh,
				OccurredAt:   slipreader.LevelHigh,
			},
		},
	}

	router := NewRouter(Deps{
		Auth: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), store.User{LineUserID: "U-switch"})))
			})
		},
		SlipReader:   ocrReader,
		SlipAIReader: slippreview.NewWorkersAIReaderWithBaseURL(aiSrv.URL, "acc", "tok", ""),
	})

	// 1. ตรวจ GET /api/slips/engines — ต้องบอกว่าเปิดทั้ง ocr และ ai
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/slips/engines", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ocr":true`) || !strings.Contains(rec.Body.String(), `"ai":true`) {
		t.Fatalf("GET /api/slips/engines status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. เรียก ?engine=ai — ต้องวิ่งไป Workers AI (ได้ 7eleven 14500)
	reqAI := makeSlipUploadRequest(t, makeJPEGBytes(t, 120, 120))
	reqAI.URL.RawQuery = "engine=ai"
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, reqAI)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"issuer":"7eleven"`) || !strings.Contains(rec.Body.String(), `"amount_satang":"14500"`) {
		t.Fatalf("engine=ai status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 3. เรียก ?engine=ocr — ต้องวิ่งไป PaddleOCR (ได้ bbl 50000)
	reqOCR := makeSlipUploadRequest(t, makeJPEGBytes(t, 120, 120))
	reqOCR.URL.RawQuery = "engine=ocr"
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, reqOCR)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"issuer":"bbl"`) || !strings.Contains(rec.Body.String(), `"amount_satang":"50000"`) {
		t.Fatalf("engine=ocr status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 4. engine ไม่ถูกต้อง — ต้องได้ 400
	reqBad := makeSlipUploadRequest(t, makeJPEGBytes(t, 120, 120))
	reqBad.URL.RawQuery = "engine=magic"
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, reqBad)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid engine status=%d; want 400", rec.Code)
	}
}
