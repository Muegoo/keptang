package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExportCSV(t *testing.T) {
	router, _, _ := newTestAPI(t)

	body := `{"occurred_at":"2026-08-18T02:30:00Z","amount":"250.50",
	          "direction":"expense","counterparty_name":"ร้านก๋วยเตี๋ยว"}`
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(body)))
	if createRec.Code != http.StatusCreated {
		t.Fatalf("สร้างรายการไม่สำเร็จ status = %d", createRec.Code)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/export?format=csv", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Errorf("Content-Type = %q ต้องเป็น text/csv", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, ".csv") {
		t.Errorf("Content-Disposition = %q ต้องบอกชื่อไฟล์ .csv", cd)
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte{0xEF, 0xBB, 0xBF}) {
		t.Error("ไฟล์ที่ส่งกลับต้องมี BOM")
	}
	if !strings.Contains(rec.Body.String(), "ร้านก๋วยเตี๋ยว") {
		t.Errorf("ไฟล์ไม่มีข้อมูลที่บันทึกไว้:\n%s", rec.Body.String())
	}
}

func TestExportXLSX(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/export?format=xlsx", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, ".xlsx") {
		t.Errorf("Content-Disposition = %q ต้องบอกชื่อไฟล์ .xlsx", cd)
	}
	// ไฟล์ xlsx คือ zip จึงขึ้นต้นด้วย PK
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("PK")) {
		t.Error("ไฟล์ที่ส่งกลับไม่ใช่ไฟล์ xlsx")
	}
}

func TestExportRejectsUnknownFormat(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/export?format=pdf", nil))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400", rec.Code)
	}
}

func TestExportShowsCategoryName(t *testing.T) {
	router, _, _ := newTestAPI(t)

	catRec := httptest.NewRecorder()
	router.ServeHTTP(catRec, httptest.NewRequest(http.MethodPost, "/api/categories",
		strings.NewReader(`{"name":"กาแฟ","kind":"expense"}`)))
	categoryID := strings.Split(strings.Split(catRec.Body.String(), `"id":"`)[1], `"`)[0]

	body := `{"occurred_at":"2026-08-18T02:30:00Z","amount":"60","direction":"expense","category_id":"` + categoryID + `"}`
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(body)))
	if createRec.Code != http.StatusCreated {
		t.Fatalf("สร้างรายการไม่สำเร็จ: %s", createRec.Body.String())
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/export?format=csv", nil))

	if !strings.Contains(rec.Body.String(), "กาแฟ") {
		t.Errorf("ไฟล์ต้องแสดงชื่อหมวดหมู่ ไม่ใช่ id:\n%s", rec.Body.String())
	}
}
