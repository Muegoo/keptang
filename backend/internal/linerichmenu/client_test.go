package linerichmenu

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// เทสต์ทั้งหมดยิงใส่ httptest ไม่แตะเน็ตเวิร์กจริงและไม่ต้องใช้ token จริง
func newTestClient(t *testing.T, api, data *httptest.Server) *Client {
	t.Helper()
	c := New("test-token")
	c.apiBase = api.URL
	c.dataBase = data.URL
	return c
}

func TestCreateSendsMenuAndReturnsID(t *testing.T) {
	var gotPath, gotMethod, gotAuth string
	var gotBody map[string]any

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"richMenuId":"richmenu-abc123"}`))
	}))
	defer api.Close()
	data := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer data.Close()

	c := newTestClient(t, api, data)
	id, err := c.Create(context.Background(), Menu{
		Size:        Size{Width: 2500, Height: 1686},
		Name:        "slipjot",
		ChatBarText: "เปิดแอป",
		Areas: []Area{{
			Bounds: Bounds{X: 0, Y: 0, Width: 2500, Height: 1686},
			Action: Action{Type: "uri", Label: "เปิด", URI: "https://liff.line.me/1234-abcd"},
		}},
	})
	if err != nil {
		t.Fatalf("Create คืน error: %v", err)
	}

	if id != "richmenu-abc123" {
		t.Errorf("id = %q", id)
	}
	if gotMethod != http.MethodPost || gotPath != "/v2/bot/richmenu" {
		t.Errorf("ยิงไป %s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	// LINE ใช้ camelCase — ถ้า json tag ผิดจะถูกปฏิเสธตอนยิงจริงเท่านั้น
	if _, ok := gotBody["chatBarText"]; !ok {
		t.Errorf("body ต้องมีคีย์ chatBarText: %v", gotBody)
	}
	if _, ok := gotBody["size"]; !ok {
		t.Errorf("body ต้องมีคีย์ size: %v", gotBody)
	}
}

// เราจงใจไม่ตรวจกฎเรื่องขนาดรูป/น้ำหนักไฟล์เองเพื่อไม่ให้ตรรกะเพี้ยนจากของ LINE
// ดังนั้นข้อความ error จาก LINE ต้องส่งถึงผู้ใช้ครบ ไม่ถูกกลืนหาย
func TestCreateSurfacesLineErrorMessage(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"size must be 2500x1686 or 2500x843"}`))
	}))
	defer api.Close()
	data := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer data.Close()

	c := newTestClient(t, api, data)
	_, err := c.Create(context.Background(), Menu{Name: "x"})
	if err == nil {
		t.Fatal("ต้องคืน error เมื่อ LINE ตอบ 400")
	}
	if !strings.Contains(err.Error(), "size must be 2500x1686") {
		t.Errorf("error ต้องมีข้อความจาก LINE ด้วย ได้: %v", err)
	}
}

// token เป็น secret — ห้ามหลุดเข้า error ที่อาจถูก log หรือ paste ลง issue
func TestErrorsNeverLeakToken(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Invalid access token"}`))
	}))
	defer api.Close()
	data := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer data.Close()

	c := newTestClient(t, api, data)
	_, err := c.Create(context.Background(), Menu{Name: "x"})
	if err == nil {
		t.Fatal("ต้องคืน error")
	}
	if strings.Contains(err.Error(), "test-token") {
		t.Errorf("error หลุด token ออกมา: %v", err)
	}
}

// จุดที่พลาดง่ายที่สุดของ API ชุดนี้ — อัปโหลดรูปอยู่คนละ host กับ endpoint อื่น
func TestUploadImageGoesToDataHostWithContentType(t *testing.T) {
	apiHit := false
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiHit = true
	}))
	defer api.Close()

	var gotPath, gotContentType string
	var gotBody []byte
	data := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
	}))
	defer data.Close()

	c := newTestClient(t, api, data)
	if err := c.UploadImage(context.Background(), "richmenu-abc", []byte("PNGDATA"), "image/png"); err != nil {
		t.Fatalf("UploadImage คืน error: %v", err)
	}

	if apiHit {
		t.Error("อัปโหลดรูปต้องไม่ยิงไป api.line.me — ต้องเป็น api-data.line.me")
	}
	if gotPath != "/v2/bot/richmenu/richmenu-abc/content" {
		t.Errorf("path = %q", gotPath)
	}
	if gotContentType != "image/png" {
		t.Errorf("Content-Type = %q", gotContentType)
	}
	if string(gotBody) != "PNGDATA" {
		t.Errorf("body = %q", gotBody)
	}
}

func TestSetDefault(t *testing.T) {
	var gotPath, gotMethod string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
	}))
	defer api.Close()
	data := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer data.Close()

	c := newTestClient(t, api, data)
	if err := c.SetDefault(context.Background(), "richmenu-abc"); err != nil {
		t.Fatalf("SetDefault คืน error: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/v2/bot/user/all/richmenu/richmenu-abc" {
		t.Errorf("ยิงไป %s %s", gotMethod, gotPath)
	}
}

func TestListAndDelete(t *testing.T) {
	var deletePath, deleteMethod string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deletePath, deleteMethod = r.URL.Path, r.Method
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"richmenus":[{"richMenuId":"rm-1","name":"เมนูเก่า","chatBarText":"เปิด"}]}`))
	}))
	defer api.Close()
	data := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer data.Close()

	c := newTestClient(t, api, data)

	menus, err := c.List(context.Background())
	if err != nil {
		t.Fatalf("List คืน error: %v", err)
	}
	if len(menus) != 1 || menus[0].RichMenuID != "rm-1" || menus[0].Name != "เมนูเก่า" {
		t.Errorf("menus = %+v", menus)
	}

	if err := c.Delete(context.Background(), "rm-1"); err != nil {
		t.Fatalf("Delete คืน error: %v", err)
	}
	if deleteMethod != http.MethodDelete || deletePath != "/v2/bot/richmenu/rm-1" {
		t.Errorf("ยิงไป %s %s", deleteMethod, deletePath)
	}
}
