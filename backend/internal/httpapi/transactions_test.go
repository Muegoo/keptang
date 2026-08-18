package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateTransactionAcceptsAmountAsString(t *testing.T) {
	router, _, _ := newTestAPI(t)

	body := `{"occurred_at":"2026-08-18T09:30:00Z","amount":"250.50",
	          "direction":"expense","counterparty_name":"ร้านก๋วยเตี๋ยว","note":"มื้อเที่ยง"}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(body)))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d ต้องการ 201 (body: %s)", rec.Code, rec.Body.String())
	}

	var created struct {
		ID     string `json:"id"`
		Amount string `json:"amount"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("อ่าน JSON ไม่สำเร็จ: %v", err)
	}
	if created.Amount != "250.50" {
		t.Errorf("amount = %q ต้องการ %q — ส่งกลับเป็นข้อความเพื่อไม่ให้ JSON แปลงเป็น float",
			created.Amount, "250.50")
	}
}

func TestCreateTransactionRejectsBadAmount(t *testing.T) {
	router, _, _ := newTestAPI(t)

	bad := []string{
		`{"occurred_at":"2026-08-18T09:30:00Z","amount":"250.505","direction":"expense"}`,
		`{"occurred_at":"2026-08-18T09:30:00Z","amount":"-5","direction":"expense"}`,
		`{"occurred_at":"2026-08-18T09:30:00Z","amount":"0","direction":"expense"}`,
		`{"occurred_at":"2026-08-18T09:30:00Z","amount":"abc","direction":"expense"}`,
	}
	for _, body := range bad {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %s ได้ status %d ต้องการ 400", body, rec.Code)
		}
	}
}

func TestCreateTransactionRejectsBadDirection(t *testing.T) {
	router, _, _ := newTestAPI(t)

	body := `{"occurred_at":"2026-08-18T09:30:00Z","amount":"100","direction":"ไม่รู้"}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(body)))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400", rec.Code)
	}
}

func TestListTransactionsReturnsEmptyArrayNotNull(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/transactions", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"transactions":[]`) {
		t.Errorf("body = %s ต้องมี transactions เป็น array ว่าง", rec.Body.String())
	}
}
