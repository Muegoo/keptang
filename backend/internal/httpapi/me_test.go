package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Muegoo/slipjot/backend/internal/auth"
	"github.com/Muegoo/slipjot/backend/internal/store"
	"github.com/google/uuid"
)

// stubAuth แทน middleware จริง เพื่อเทสต์ handler โดยไม่ต้องมี token จริง
func stubAuth(user store.User) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), user)))
		})
	}
}

func TestMeReturnsCurrentUser(t *testing.T) {
	user := store.User{
		ID:          uuid.New(),
		LineUserID:  "U-me",
		DisplayName: "ธิติวุฒิ",
		Timezone:    "Asia/Bangkok",
	}
	router := NewRouter(Deps{Auth: stubAuth(user)})

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d ต้องการ 200 (body: %s)", rec.Code, rec.Body.String())
	}

	var body struct {
		DisplayName string `json:"display_name"`
		Timezone    string `json:"timezone"`
		LineUserID  string `json:"line_user_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("อ่าน JSON ไม่สำเร็จ: %v", err)
	}
	if body.DisplayName != "ธิติวุฒิ" {
		t.Errorf("display_name = %q", body.DisplayName)
	}
	if body.Timezone != "Asia/Bangkok" {
		t.Errorf("timezone = %q", body.Timezone)
	}
	if body.LineUserID != "" {
		t.Error("ห้ามส่ง line_user_id กลับไปให้ client โดยไม่จำเป็น")
	}
}

// ถ้าใครลืมประกอบ deps.Auth ตอนสร้าง router (เช่นแก้ main.go ผิด) ต้อง fail closed
// ไม่ใช่เสิร์ฟ /api/ ทั้งชุดแบบไม่ตรวจสิทธิ์ — ห้ามมีโหมด "เปิดหมด" อยู่ในโค้ดเด็ดขาด
func TestApiRejectsWhenNoAuthConfigured(t *testing.T) {
	router := NewRouter(Deps{})

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d ต้องการ 401 (body: %s)", rec.Code, rec.Body.String())
	}
}
