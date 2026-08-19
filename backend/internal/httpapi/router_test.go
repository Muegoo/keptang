package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthzReturnsOK(t *testing.T) {
	router := NewRouter(Deps{})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d ต้องการ %d", rec.Code, http.StatusOK)
	}
}

func TestUnknownPathReturns404(t *testing.T) {
	router := NewRouter(Deps{})

	req := httptest.NewRequest(http.MethodGet, "/ไม่มีเส้นทางนี้", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d ต้องการ %d", rec.Code, http.StatusNotFound)
	}
}

func TestCORSAllowsConfiguredOrigin(t *testing.T) {
	router := NewRouter(Deps{WebOrigin: "http://localhost:3000"})

	req := httptest.NewRequest(http.MethodOptions, "/api/transactions", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("preflight status = %d ต้องการ 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
}

// เบราว์เซอร์ซ่อน response header ทุกตัวที่ไม่ได้อยู่ใน CORS-safelist จาก JavaScript
// เว้นแต่ server ประกาศผ่าน Access-Control-Expose-Headers — Content-Disposition ไม่ได้อยู่ใน
// safelist ถ้าไม่ประกาศ ฝั่งเว็บจะอ่านชื่อไฟล์ที่ /api/export ตั้งให้ไม่ได้เลย
func TestCORSExposesContentDispositionForDownloads(t *testing.T) {
	router := NewRouter(Deps{WebOrigin: "http://localhost:3000"})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Content-Disposition" {
		t.Errorf("Access-Control-Expose-Headers = %q ต้องการ %q", got, "Content-Disposition")
	}
}

// ถ้าไม่มี Vary: Origin แคชตัวกลางอาจเก็บ response ที่มี Access-Control-Allow-Origin
// ของ origin หนึ่งไว้แล้วเสิร์ฟให้อีก origin หนึ่ง
func TestCORSSetsVaryOrigin(t *testing.T) {
	router := NewRouter(Deps{WebOrigin: "http://localhost:3000"})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q ต้องการ %q", got, "Origin")
	}
}

func TestCORSRejectsUnknownOrigin(t *testing.T) {
	router := NewRouter(Deps{WebOrigin: "http://localhost:3000"})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// /healthz ยังทำงานได้ปกติ (ไม่ได้บล็อก request) แค่ไม่ใส่ header อนุญาตให้ origin แปลกปลอม
	// เบราว์เซอร์เป็นผู้บล็อกการอ่านผลลัพธ์เองฝั่ง client ตามสเปก CORS มาตรฐาน ไม่ใช่หน้าที่ server บล็อก request
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("ต้องไม่มี Access-Control-Allow-Origin ให้ origin ที่ไม่รู้จัก ได้ %q", got)
	}
}
