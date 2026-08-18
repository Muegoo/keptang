package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Muegoo/slipjot/backend/internal/store"
	"github.com/google/uuid"
)

// fakeUsers จำลอง store เพื่อเทสต์ middleware โดยไม่ต้องพึ่งฐานข้อมูล
//
// มี method เดียวคือ EnsureUserWithDefaults ให้ตรงกับ UserEnsurer จริง — การหว่านหมวดหมู่ตั้งต้น
// เฉพาะตอนสร้าง user ใหม่ (และการ rollback ทั้งชุดถ้าหว่านพัง) เป็นเรื่องภายในของ store แล้ว
// ถูกพิสูจน์ด้วยเทสต์ระดับ store (TestEnsureUserWithDefaultsDoesNotReseedReturningUser,
// TestEnsureUserWithDefaultsRollsBackUserOnSeedFailure) ไม่ใช่หน้าที่ของ middleware อีกต่อไป
type fakeUsers struct {
	nextID uuid.UUID
}

func (f *fakeUsers) EnsureUserWithDefaults(_ context.Context, lineUserID, displayName string) (store.User, error) {
	return store.User{
		ID:          f.nextID,
		LineUserID:  lineUserID,
		DisplayName: displayName,
		Timezone:    "Asia/Bangkok",
	}, nil
}

func TestMiddlewareRejectsMissingHeader(t *testing.T) {
	key := newTestKey(t)
	handler := Middleware(newVerifier(t, key), &fakeUsers{nextID: uuid.New()})(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler ไม่ควรถูกเรียกเมื่อไม่มี Authorization")
		}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/me", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d ต้องการ 401", rec.Code)
	}
}

func TestMiddlewareRejectsBadToken(t *testing.T) {
	key := newTestKey(t)
	handler := Middleware(newVerifier(t, key), &fakeUsers{nextID: uuid.New()})(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler ไม่ควรถูกเรียกเมื่อ token ใช้ไม่ได้")
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer token.ปลอม.มาก")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d ต้องการ 401", rec.Code)
	}
	assertBodyLeaksNothing(t, rec.Body.String(), "token.ปลอม.มาก")
}

// พิสูจน์ carry-over finding จาก Task 6-7: ทั้งเหตุผลที่ JWT library ปฏิเสธ token (expired/signature/
// audience) และค่า kid ที่ผู้โจมตีใส่มาเอง (ถูก interpolate ด้วย %q ใน LineKeySource) ห้ามหลุดออกไปใน
// response body — ต้องอยู่แค่ใน log ฝั่งเซิร์ฟเวอร์เท่านั้น
func TestMiddlewareRejectsUnknownKIDWithoutLeakingKIDInBody(t *testing.T) {
	key := newTestKey(t)
	handler := Middleware(newVerifier(t, key), &fakeUsers{nextID: uuid.New()})(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler ไม่ควรถูกเรียกเมื่อ kid หาไม่เจอ")
		}))

	const leakedKIDMarker = "MARKER-KID-ไม่มีอยู่จริง-9999"
	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+signES256(t, key, leakedKIDMarker, validClaims()))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d ต้องการ 401", rec.Code)
	}
	assertBodyLeaksNothing(t, rec.Body.String(), leakedKIDMarker)
}

// assertBodyLeaksNothing เช็คว่า body การตอบ 401 ไม่มีคำใบ้ว่า token พังตรงไหน หรือค่าลับที่ระบุ
// เพื่อไม่ให้ error message ของ JWT library กลายเป็นช่องทาง information leak หรือ reflection ไปหา client
func assertBodyLeaksNothing(t *testing.T, body, secret string) {
	t.Helper()
	lower := strings.ToLower(body)
	forbidden := []string{"expired", "signature", "audience", "kid"}
	if secret != "" {
		forbidden = append(forbidden, secret)
	}
	for _, word := range forbidden {
		if strings.Contains(lower, strings.ToLower(word)) {
			t.Errorf("response body มีคำว่า %q หลุดออกมา — ห้ามส่งรายละเอียด error กลับ client (body: %q)", word, body)
		}
	}
}

func TestMiddlewarePutsUserInContext(t *testing.T) {
	key := newTestKey(t)
	users := &fakeUsers{nextID: uuid.New()}

	var seen store.User
	handler := Middleware(newVerifier(t, key), users)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFrom(r.Context())
			if !ok {
				t.Fatal("handler หา user ใน context ไม่เจอ")
			}
			seen = u
			w.WriteHeader(http.StatusOK)
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+signES256(t, key, testKID, validClaims()))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d ต้องการ 200", rec.Code)
	}
	if seen.LineUserID != "U-abcdef" {
		t.Errorf("LineUserID ใน context = %q", seen.LineUserID)
	}
}
