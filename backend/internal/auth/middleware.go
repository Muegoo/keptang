package auth

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/Muegoo/keptang/backend/internal/store"
)

// UserEnsurer คือส่วนของ store ที่ middleware ต้องใช้
// ประกาศเป็น interface เพื่อให้เทสต์ middleware ได้โดยไม่ต้องมีฐานข้อมูล
//
// เป็น method เดียวที่ทำสองอย่างในธุรกรรมเดียว (หา/สร้าง user + หว่านหมวดหมู่ตั้งต้น) โดยตั้งใจ
// ถ้าแยกเป็นสอง method แล้ว middleware เรียกต่อกันเอง การหว่านหมวดหมู่พังกลางคันจะทำให้ user
// ที่ถูกสร้างไปแล้ว (commit แยกต่างหาก) ค้างอยู่แบบหมวดหมู่ไม่ครบถาวร เพราะรอบถัดไปจะเจอ user เดิม
// แล้วคิดว่าไม่ใช่ของใหม่ จึงไม่มีใครลองหว่านซ้ำให้อีกเลย — ดู store.EnsureUserWithDefaults
type UserEnsurer interface {
	EnsureUserWithDefaults(ctx context.Context, lineUserID, displayName string) (store.User, error)
}

type contextKey struct{}

var userKey contextKey

// UserFrom ดึงผู้ใช้ปัจจุบันออกจาก context
// handler ที่อยู่หลัง Middleware เรียกอันนี้แทนการอ่านค่าใด ๆ จาก request
func UserFrom(ctx context.Context) (store.User, bool) {
	u, ok := ctx.Value(userKey).(store.User)
	return u, ok
}

// Middleware ตรวจ ID token แล้วแนบผู้ใช้ที่ยืนยันแล้วไปกับ context
//
// สำคัญ: user id มาจาก payload ที่ผ่านการตรวจลายเซ็นแล้วเท่านั้น
// ไม่มีจุดไหนที่อ่าน user id จาก body หรือ query string ของ client
func Middleware(verifier *Verifier, users UserEnsurer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r)
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "ต้องส่ง LIFF ID token มาใน Authorization")
				return
			}

			identity, err := verifier.Verify(r.Context(), token)
			if err != nil {
				// ไม่บอกรายละเอียดกับ client ว่าพังตรงไหน แต่เก็บ log ไว้ให้เราดู
				log.Printf("ปฏิเสธ token: %v", err)
				writeAuthError(w, http.StatusUnauthorized, "ID token ใช้ไม่ได้")
				return
			}

			user, err := users.EnsureUserWithDefaults(r.Context(), identity.LineUserID, identity.DisplayName)
			if err != nil {
				log.Printf("หาหรือสร้างผู้ใช้พร้อมหมวดหมู่ตั้งต้นไม่สำเร็จ: %v", err)
				writeAuthError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
				return
			}

			ctx := context.WithValue(r.Context(), userKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	token, found := strings.CutPrefix(header, "Bearer ")
	if !found || strings.TrimSpace(token) == "" {
		return "", false
	}
	return strings.TrimSpace(token), true
}

// WithUser แนบผู้ใช้เข้ากับ context ใช้ในเทสต์ของ package อื่น
// โค้ดจริงไม่ควรเรียกอันนี้ ให้ Middleware เป็นคนแนบเท่านั้น
func WithUser(ctx context.Context, user store.User) context.Context {
	return context.WithValue(ctx, userKey, user)
}
