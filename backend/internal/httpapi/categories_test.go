package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Muegoo/slipjot/backend/internal/store"
)

// newTestAPI สร้าง router ที่ต่อฐานข้อมูลจริง แต่ข้ามการตรวจ token
// เพราะการตรวจ token ถูกเทสต์ครบแล้วใน package auth
func newTestAPI(t *testing.T) (http.Handler, store.User, *store.Store) {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("ข้ามเทสต์ที่ต้องใช้ฐานข้อมูล: ยังไม่ได้ตั้ง TEST_DATABASE_URL")
	}
	st, err := store.OpenForTest(context.Background(), url)
	if err != nil {
		t.Fatalf("เปิดฐานข้อมูลสำหรับเทสต์ไม่สำเร็จ: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	user, _, err := st.EnsureUser(context.Background(), "U-api", "ผู้ใช้ทดสอบ")
	if err != nil {
		t.Fatalf("สร้างผู้ใช้ทดสอบไม่สำเร็จ: %v", err)
	}
	return NewRouter(Deps{Store: st, Auth: stubAuth(user)}), user, st
}

func TestListCategoriesReturnsEmptyArrayNotNull(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/categories", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body: %s)", rec.Code, rec.Body.String())
	}
	// ต้องเป็น [] ไม่ใช่ null ไม่งั้นฝั่ง LIFF ต้องเขียนเช็ค null เพิ่มทุกที่
	if !strings.Contains(rec.Body.String(), `"categories":[]`) {
		t.Errorf("body = %s ต้องมี categories เป็น array ว่าง", rec.Body.String())
	}
}

func TestCreateThenListCategory(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/categories",
		strings.NewReader(`{"name":"กาแฟ","kind":"expense"}`))
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d ต้องการ 201 (body: %s)", rec.Code, rec.Body.String())
	}

	var created struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("อ่าน JSON ไม่สำเร็จ: %v", err)
	}
	if created.ID == "" {
		t.Error("ต้องคืน id ของหมวดหมู่ที่สร้าง")
	}
	if created.Name != "กาแฟ" {
		t.Errorf("name = %q", created.Name)
	}

	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/categories", nil))
	if !strings.Contains(listRec.Body.String(), "กาแฟ") {
		t.Errorf("รายการหมวดหมู่ไม่มีของที่เพิ่งสร้าง: %s", listRec.Body.String())
	}
}

func TestCreateCategoryRejectsBadKind(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/categories",
		strings.NewReader(`{"name":"มั่ว","kind":"อะไรก็ไม่รู้"}`))
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400", rec.Code)
	}
}

func TestCreateCategoryRejectsEmptyName(t *testing.T) {
	router, _, _ := newTestAPI(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/categories",
		strings.NewReader(`{"name":"   ","kind":"expense"}`))
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d ต้องการ 400", rec.Code)
	}
}

// ชื่อซ้ำเป็นความผิดของผู้ใช้ (400) ต้องแยกจาก error ฝั่งระบบ (500) ที่ store.CreateCategory
// อาจคืนด้วยเหตุผลอื่น (คอนเนกชันหลุด, context ถูกยกเลิก ฯลฯ) — เทสต์นี้พิสูจน์ว่า handler
// เห็น store.ErrDuplicateCategory ที่ส่งผ่านมาจริง ๆ แล้วแปลงเป็น 400 ไม่ใช่ 500
func TestCreateCategoryRejectsDuplicateViaAPI(t *testing.T) {
	router, _, _ := newTestAPI(t)

	body := `{"name":"ซ้ำกัน","kind":"expense"}`

	first := httptest.NewRecorder()
	router.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/api/categories", strings.NewReader(body)))
	if first.Code != http.StatusCreated {
		t.Fatalf("สร้างครั้งแรก status = %d ต้องการ 201 (body: %s)", first.Code, first.Body.String())
	}

	second := httptest.NewRecorder()
	router.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/api/categories", strings.NewReader(body)))
	if second.Code != http.StatusBadRequest {
		t.Errorf("สร้างซ้ำ status = %d ต้องการ 400 (body: %s)", second.Code, second.Body.String())
	}
}
