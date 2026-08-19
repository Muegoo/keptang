// Package httpapi แปลง HTTP request เป็นการเรียก logic แล้วแปลงผลกลับเป็น HTTP response
// ไม่มี SQL อยู่ใน package นี้
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Muegoo/slipjot/backend/internal/auth"
	"github.com/Muegoo/slipjot/backend/internal/store"
)

type Deps struct {
	Store *store.Store
	Auth  func(http.Handler) http.Handler
	// WebOrigin คือ origin ของเว็บ LIFF ที่อนุญาตให้เรียกข้าม origin ได้ เช่น "http://localhost:3000"
	WebOrigin string
}

func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()

	// /healthz ต้องเรียกได้โดยไม่ต้องล็อกอิน เพราะ docker ใช้เช็คว่าบริการยังอยู่ไหม
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	api := http.NewServeMux()
	api.HandleFunc("GET /api/me", handleMe)
	api.Handle("GET /api/categories", handleListCategories(deps.Store))
	api.Handle("POST /api/categories", handleCreateCategory(deps.Store))
	api.Handle("POST /api/transactions", handleCreateTransaction(deps.Store))
	api.Handle("GET /api/transactions", handleListTransactions(deps.Store))
	api.Handle("GET /api/transactions/{id}", handleGetTransaction(deps.Store))
	api.Handle("PUT /api/transactions/{id}", handleUpdateTransaction(deps.Store))
	api.Handle("DELETE /api/transactions/{id}", handleDeleteTransaction(deps.Store))
	api.Handle("PATCH /api/transactions/bulk", handleBulkUpdateTransactions(deps.Store))
	api.Handle("GET /api/export", handleExport(deps.Store))

	mux.Handle("/api/", requireAuth(deps.Auth)(api))

	return withCORS(deps.WebOrigin, mux)
}

// withCORS อนุญาตเฉพาะ origin เดียวที่ตั้งค่าไว้ ไม่ใช้ "*" เพราะ endpoint พวกนี้ต้องแนบ
// Authorization header เสมอ ซึ่งสเปก CORS ห้ามใช้ "*" ร่วมกับ credential แบบนั้นอยู่แล้ว
//
// ห่ออยู่นอกสุดของ mux (ก่อนถึง requireAuth) เพราะ preflight (OPTIONS) ของเบราว์เซอร์
// ไม่แนบ Authorization header มาด้วย ถ้าปล่อยให้ requireAuth เห็นก่อนจะโดนปฏิเสธ 401 เสมอ
func withCORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		// คำตอบต่างกันตาม Origin ที่ส่งมา — ต้องบอกแคชตัวกลางไม่ให้เอาคำตอบของ origin หนึ่ง
		// ไปเสิร์ฟให้อีก origin หนึ่ง ตั้งเสมอแม้ origin จะไม่ผ่านก็ตาม
		w.Header().Set("Vary", "Origin")
		if allowedOrigin != "" && origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			// เบราว์เซอร์ซ่อน header ที่ไม่อยู่ใน CORS-safelist จาก JavaScript
			// ถ้าไม่ประกาศตัวนี้ ฝั่งเว็บอ่านชื่อไฟล์ที่ /api/export ตั้งให้ไม่ได้
			w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requireAuth คืน deps.Auth ถ้ามี ถ้าไม่มีคืน middleware ที่ปฏิเสธทุก request แทน
//
// ห้ามมีโหมด "เสิร์ฟ /api/ ทั้งชุดโดยไม่ตรวจสิทธิ์" อยู่ในโค้ดเลย — ถ้าใครลืมประกอบ Auth
// เข้ามาตอนสร้าง Deps (เช่นตอนสร้าง main.go ผิด) ต้อง fail closed ไม่ใช่ fail open
// จะได้ไม่มี handler ในอนาคตที่ลืมเช็ค auth.UserFrom เอง แล้วหลุดรอดไปเป็นช่องโหว่
func requireAuth(auth func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	if auth != nil {
		return auth
	}
	return func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "ต้องยืนยันตัวตนก่อนใช้งาน", http.StatusUnauthorized)
		})
	}
}

func handleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		http.Error(w, "ไม่พบผู้ใช้", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"display_name": user.DisplayName,
		"timezone":     user.Timezone,
	})
}

// writeJSON ส่งคำตอบเป็น JSON ใช้ร่วมกันทุก handler
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("เขียน JSON ตอบกลับไม่สำเร็จ: %v", err)
	}
}

// writeError ส่ง error เป็น JSON เพื่อให้ฝั่ง LIFF อ่านง่าย
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
