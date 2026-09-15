package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/Muegoo/keptang/backend/internal/store"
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

// พิสูจน์ว่า handler เห็น store.ErrNotFound ที่ CreateTransaction คืนเมื่อ category_id
// เป็นของผู้ใช้คนอื่น แล้วแปลงเป็น 400 (ความผิดผู้ใช้) ไม่ใช่ 500
func TestCreateTransactionRejectsCategoryFromAnotherUserViaAPI(t *testing.T) {
	router, _, st := newTestAPI(t)

	otherUser, _, err := st.EnsureUser(context.Background(), "U-other", "ผู้ใช้อีกคน")
	if err != nil {
		t.Fatalf("สร้างผู้ใช้อีกคนไม่สำเร็จ: %v", err)
	}
	otherCategory, err := st.CreateCategory(context.Background(), otherUser.ID, "ของคนอื่น", "expense")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ของผู้ใช้อีกคนไม่สำเร็จ: %v", err)
	}

	body := fmt.Sprintf(
		`{"occurred_at":"2026-08-18T09:30:00Z","amount":"100","direction":"expense","category_id":%q}`,
		otherCategory.ID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(body)))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400 (body: %s)", rec.Code, rec.Body.String())
	}
}

func TestUpdateAndDeleteTransactionOverHTTP(t *testing.T) {
	router, _, _ := newTestAPI(t)

	createBody := `{"occurred_at":"2026-08-18T09:30:00Z","amount":"100","direction":"expense","note":"ก่อนแก้"}`
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(createBody)))
	if createRec.Code != http.StatusCreated {
		t.Fatalf("สร้างไม่สำเร็จ status = %d", createRec.Code)
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("อ่าน JSON ไม่สำเร็จ: %v", err)
	}

	updateBody := `{"occurred_at":"2026-08-19T09:30:00Z","amount":"200","direction":"income","note":"หลังแก้"}`
	updateRec := httptest.NewRecorder()
	router.ServeHTTP(updateRec, httptest.NewRequest(http.MethodPut, "/api/transactions/"+created.ID, strings.NewReader(updateBody)))
	if updateRec.Code != http.StatusOK {
		t.Fatalf("แก้ไม่สำเร็จ status = %d (body: %s)", updateRec.Code, updateRec.Body.String())
	}

	deleteRec := httptest.NewRecorder()
	router.ServeHTTP(deleteRec, httptest.NewRequest(http.MethodDelete, "/api/transactions/"+created.ID, nil))
	if deleteRec.Code != http.StatusNoContent {
		t.Fatalf("ลบไม่สำเร็จ status = %d", deleteRec.Code)
	}

	deleteAgainRec := httptest.NewRecorder()
	router.ServeHTTP(deleteAgainRec, httptest.NewRequest(http.MethodDelete, "/api/transactions/"+created.ID, nil))
	if deleteAgainRec.Code != http.StatusNotFound {
		t.Errorf("ลบซ้ำได้ status = %d ต้องการ 404", deleteAgainRec.Code)
	}
}

func TestUpdateTransactionRejectsBadID(t *testing.T) {
	router, _, _ := newTestAPI(t)

	body := `{"occurred_at":"2026-08-18T09:30:00Z","amount":"100","direction":"expense"}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/transactions/ไม่ใช่-uuid", strings.NewReader(body)))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400", rec.Code)
	}
}

// เหมือน TestCreateTransactionRejectsCategoryFromAnotherUserViaAPI แต่ผ่านเส้นทางแก้ไข
func TestUpdateTransactionRejectsCategoryFromAnotherUserViaAPI(t *testing.T) {
	router, user, st := newTestAPI(t)

	otherUser, _, err := st.EnsureUser(context.Background(), "U-other-upd", "ผู้ใช้อีกคน")
	if err != nil {
		t.Fatalf("สร้างผู้ใช้อีกคนไม่สำเร็จ: %v", err)
	}
	otherCategory, err := st.CreateCategory(context.Background(), otherUser.ID, "ของคนอื่น 2", "expense")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ของผู้ใช้อีกคนไม่สำเร็จ: %v", err)
	}
	own, err := st.CreateTransaction(context.Background(), user.ID, store.NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
	})
	if err != nil {
		t.Fatalf("สร้างรายการของ user ไม่สำเร็จ: %v", err)
	}

	body := fmt.Sprintf(
		`{"occurred_at":"2026-08-18T09:30:00Z","amount":"100","direction":"expense","category_id":%q}`,
		otherCategory.ID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/transactions/"+own.ID.String(), strings.NewReader(body)))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400 (body: %s)", rec.Code, rec.Body.String())
	}
}

func TestBulkUpdateOverHTTP(t *testing.T) {
	router, _, _ := newTestAPI(t)

	catRec := httptest.NewRecorder()
	router.ServeHTTP(catRec, httptest.NewRequest(http.MethodPost, "/api/categories",
		strings.NewReader(`{"name":"อาหาร","kind":"expense"}`)))
	var category struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(catRec.Body.Bytes(), &category); err != nil {
		t.Fatalf("อ่านหมวดหมู่ไม่สำเร็จ: %v", err)
	}

	ids := []string{}
	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions",
			strings.NewReader(`{"occurred_at":"2026-08-18T09:30:00Z","amount":"50","direction":"expense"}`)))
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatalf("อ่านรายการที่สร้างไม่สำเร็จ: %v", err)
		}
		ids = append(ids, created.ID)
	}

	body := `{"ids":["` + ids[0] + `","` + ids[1] + `"],"set":{"category_id":"` + category.ID + `"}}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/transactions/bulk", strings.NewReader(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d ต้องการ 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"updated":2`) {
		t.Errorf("body = %s ต้องบอกว่าแก้ไป 2 รายการ", rec.Body.String())
	}
}

func TestBulkUpdateRejectsUnknownID(t *testing.T) {
	router, _, _ := newTestAPI(t)

	body := `{"ids":["11111111-1111-1111-1111-111111111111"],"set":{"note":"แอบแก้"}}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/transactions/bulk", strings.NewReader(body)))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d ต้องการ 404", rec.Code)
	}
}

// เหมือน TestUpdateTransactionRejectsCategoryFromAnotherUserViaAPI แต่ผ่านเส้นทาง bulk
func TestBulkUpdateRejectsCategoryFromAnotherUserViaAPI(t *testing.T) {
	router, user, st := newTestAPI(t)

	otherUser, _, err := st.EnsureUser(context.Background(), "U-other-bulk", "ผู้ใช้อีกคน")
	if err != nil {
		t.Fatalf("สร้างผู้ใช้อีกคนไม่สำเร็จ: %v", err)
	}
	otherCategory, err := st.CreateCategory(context.Background(), otherUser.ID, "ของคนอื่น 3", "expense")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ของผู้ใช้อีกคนไม่สำเร็จ: %v", err)
	}
	own, err := st.CreateTransaction(context.Background(), user.ID, store.NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
	})
	if err != nil {
		t.Fatalf("สร้างรายการของ user ไม่สำเร็จ: %v", err)
	}

	body := fmt.Sprintf(`{"ids":[%q],"set":{"category_id":%q}}`, own.ID, otherCategory.ID)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/api/transactions/bulk", strings.NewReader(body)))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400 (body: %s)", rec.Code, rec.Body.String())
	}
}

func TestGetSingleTransactionOverHTTP(t *testing.T) {
	router, user, st := newTestAPI(t)

	created, err := st.CreateTransaction(context.Background(), user.ID, store.NewTransaction{
		OccurredAt:       time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
		AmountSatang:     money.Satang(12345),
		Direction:        "expense",
		CounterpartyName: "ร้านเก่า",
	})
	if err != nil {
		t.Fatalf("สร้างรายการไม่สำเร็จ: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/transactions/"+created.ID.String(), nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d ต้องการ 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "ร้านเก่า") {
		t.Errorf("body ไม่มีข้อมูลรายการ: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"123.45"`) {
		t.Errorf("amount ต้องเป็นข้อความ 123.45: %s", rec.Body.String())
	}
}

func TestGetSingleTransactionReturns404WhenMissing(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/api/transactions/11111111-1111-1111-1111-111111111111", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d ต้องการ 404", rec.Code)
	}
}
