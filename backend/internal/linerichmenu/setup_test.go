package linerichmenu

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeLine จำลอง LINE ทั้งสอง host พร้อมสวิตช์ให้แต่ละขั้นพังได้ตามต้องการ
type fakeLine struct {
	failUpload     bool
	failDelete     bool
	failSetDefault bool

	created    bool
	uploaded   bool
	setDefault bool
	deleted    bool
}

func (f *fakeLine) start(t *testing.T) *Client {
	t.Helper()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodDelete:
			f.deleted = true
			if f.failDelete {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"delete failed"}`))
			}
		case strings.HasPrefix(r.URL.Path, "/v2/bot/user/all/richmenu/"):
			f.setDefault = true
			if f.failSetDefault {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"set default failed"}`))
			}
		default:
			f.created = true
			_, _ = w.Write([]byte(`{"richMenuId":"richmenu-new"}`))
		}
	}))
	t.Cleanup(api.Close)

	data := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.uploaded = true
		if f.failUpload {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"invalid image size"}`))
		}
	}))
	t.Cleanup(data.Close)

	c := New("test-token")
	c.apiBase = api.URL
	c.dataBase = data.URL
	return c
}

func sampleMenu(t *testing.T) Menu {
	t.Helper()
	m, err := BuildMenu("single", "1234-abcd", Size{Width: 2500, Height: 1686})
	if err != nil {
		t.Fatalf("BuildMenu คืน error: %v", err)
	}
	return m
}

func TestSetupRunsAllThreeStepsInOrder(t *testing.T) {
	f := &fakeLine{}
	c := f.start(t)

	id, err := Setup(context.Background(), c, sampleMenu(t), []byte("PNG"), "image/png")
	if err != nil {
		t.Fatalf("Setup คืน error: %v", err)
	}
	if id != "richmenu-new" {
		t.Errorf("id = %q", id)
	}
	if !f.created || !f.uploaded || !f.setDefault {
		t.Errorf("ต้องทำครบสามขั้น created=%v uploaded=%v setDefault=%v", f.created, f.uploaded, f.setDefault)
	}
	if f.deleted {
		t.Error("ไม่ควรลบเมนูเมื่อทุกขั้นสำเร็จ")
	}
}

// ถ้าอัปโหลดรูปพัง เมนูเปล่าจะค้างอยู่บน LINE และกินโควตาจำนวนเมนูของ OA
// ต้องลบทิ้งให้เอง ไม่ปล่อยเป็นขยะที่ผู้ใช้ต้องไปตามเก็บเอง
func TestSetupDeletesEmptyMenuWhenImageUploadFails(t *testing.T) {
	f := &fakeLine{failUpload: true}
	c := f.start(t)

	_, err := Setup(context.Background(), c, sampleMenu(t), []byte("PNG"), "image/png")
	if err == nil {
		t.Fatal("ต้องคืน error เมื่ออัปโหลดรูปไม่สำเร็จ")
	}
	if !f.deleted {
		t.Error("ต้องลบเมนูเปล่าทิ้งเมื่ออัปโหลดรูปไม่สำเร็จ")
	}
	if !strings.Contains(err.Error(), "invalid image size") {
		t.Errorf("error ต้องบอกสาเหตุจาก LINE ด้วย ได้: %v", err)
	}
	if f.setDefault {
		t.Error("ต้องไม่ตั้งเมนูที่ไม่มีรูปเป็นเมนูเริ่มต้น")
	}
}

// กรณีแย่ที่สุด — ลบไม่สำเร็จด้วย ต้องบอก id ให้ผู้ใช้ไปลบเองได้ ไม่ใช่เงียบ
func TestSetupReportsOrphanIDWhenCleanupAlsoFails(t *testing.T) {
	f := &fakeLine{failUpload: true, failDelete: true}
	c := f.start(t)

	_, err := Setup(context.Background(), c, sampleMenu(t), []byte("PNG"), "image/png")
	if err == nil {
		t.Fatal("ต้องคืน error")
	}
	if !strings.Contains(err.Error(), "richmenu-new") {
		t.Errorf("error ต้องบอก id ที่ค้างอยู่เพื่อให้ลบเองได้ ได้: %v", err)
	}
}

// ตั้งเป็นเมนูเริ่มต้นไม่สำเร็จต่างจากอัปโหลดพัง — เมนูสมบูรณ์แล้ว แค่ยังไม่ถูกเปิดใช้
// ห้ามลบทิ้ง เพราะผู้ใช้ไปกดเปิดใช้เองใน LINE Official Account Manager ได้
func TestSetupKeepsMenuWhenOnlySetDefaultFails(t *testing.T) {
	f := &fakeLine{failSetDefault: true}
	c := f.start(t)

	_, err := Setup(context.Background(), c, sampleMenu(t), []byte("PNG"), "image/png")
	if err == nil {
		t.Fatal("ต้องคืน error")
	}
	if f.deleted {
		t.Error("ต้องไม่ลบเมนูที่อัปโหลดรูปสำเร็จแล้ว")
	}
	if !strings.Contains(err.Error(), "richmenu-new") {
		t.Errorf("error ต้องบอก id ไว้ให้ไปตั้งเองได้ ได้: %v", err)
	}
}
