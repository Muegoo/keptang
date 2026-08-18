package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Muegoo/slipjot/backend/internal/store"
	"github.com/google/uuid"
)

// fakeUsers จำลอง store เพื่อเทสต์ middleware โดยไม่ต้องพึ่งฐานข้อมูล
type fakeUsers struct {
	seededFor []uuid.UUID
	nextID    uuid.UUID
	created   bool
}

func (f *fakeUsers) EnsureUser(_ context.Context, lineUserID, displayName string) (store.User, bool, error) {
	return store.User{
		ID:          f.nextID,
		LineUserID:  lineUserID,
		DisplayName: displayName,
		Timezone:    "Asia/Bangkok",
	}, f.created, nil
}

func (f *fakeUsers) SeedDefaultCategories(_ context.Context, userID uuid.UUID) error {
	f.seededFor = append(f.seededFor, userID)
	return nil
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

func TestMiddlewareSeedsCategoriesOnlyForNewUser(t *testing.T) {
	key := newTestKey(t)

	newUser := &fakeUsers{nextID: uuid.New(), created: true}
	handlerNew := Middleware(newVerifier(t, key), newUser)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	reqNew := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	reqNew.Header.Set("Authorization", "Bearer "+signES256(t, key, testKID, validClaims()))
	handlerNew.ServeHTTP(httptest.NewRecorder(), reqNew)

	if len(newUser.seededFor) != 1 {
		t.Errorf("ผู้ใช้ใหม่ต้องได้หมวดหมู่ตั้งต้น 1 ครั้ง แต่ได้ %d", len(newUser.seededFor))
	}

	oldUser := &fakeUsers{nextID: uuid.New(), created: false}
	handlerOld := Middleware(newVerifier(t, key), oldUser)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	reqOld := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	reqOld.Header.Set("Authorization", "Bearer "+signES256(t, key, testKID, validClaims()))
	handlerOld.ServeHTTP(httptest.NewRecorder(), reqOld)

	if len(oldUser.seededFor) != 0 {
		t.Errorf("ผู้ใช้เดิมต้องไม่ถูกหว่านซ้ำ แต่ถูกหว่าน %d ครั้ง", len(oldUser.seededFor))
	}
}
