// Package httpapi แปลง HTTP request เป็นการเรียก logic แล้วแปลงผลกลับเป็น HTTP response
// ไม่มี SQL อยู่ใน package นี้
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/slippreview"
	"github.com/Muegoo/keptang/backend/internal/store"
)

const (
	singleJSONLimit = 64 << 10
	batchJSONLimit  = 1 << 20
)

func decodeJSONBody(w http.ResponseWriter, r *http.Request, target any, limit int64) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("มี JSON มากกว่าหนึ่งค่าใน body")
		}
		return err
	}
	return nil
}

type Deps struct {
	Store        *store.Store
	Auth         func(http.Handler) http.Handler
	SlipReader   slippreview.Reader
	SlipAIReader slippreview.Reader
	LineWebhook  http.Handler
	// WebOrigin คือ origin ของเว็บที่อนุญาตให้เรียกข้าม origin ได้ คั่นหลายค่าได้ด้วยเครื่องหมายจุลภาค
	WebOrigin string
}

func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()

	// /healthz ต้องเรียกได้โดยไม่ต้องล็อกอิน เพราะ docker ใช้เช็คว่าบริการยังอยู่ไหม
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// /webhooks/line ตรวจสิทธิ์ด้วย HMAC-SHA256 X-Line-Signature แทน LIFF Bearer token
	if deps.LineWebhook != nil {
		mux.Handle("POST /webhooks/line", deps.LineWebhook)
	}

	api := http.NewServeMux()
	api.HandleFunc("GET /api/me", handleMe)
	api.Handle("GET /api/categories", handleListCategories(deps.Store))
	api.Handle("POST /api/categories", handleCreateCategory(deps.Store))
	api.Handle("GET /api/accounts", handleListAccounts(deps.Store))
	api.Handle("POST /api/accounts", handleCreateAccount(deps.Store))
	api.Handle("PUT /api/accounts/{id}", handleUpdateAccount(deps.Store))
	api.Handle("DELETE /api/accounts/{id}", handleDeleteAccount(deps.Store))
	api.Handle("GET /api/settings", handleGetSettings(deps.Store))
	api.Handle("PUT /api/settings", handlePutSettings(deps.Store))
	api.Handle("GET /api/category-rules", handleListCategoryRules(deps.Store))
	api.Handle("POST /api/category-rules", handleCreateCategoryRule(deps.Store))
	api.Handle("PUT /api/category-rules/{id}", handleUpdateCategoryRule(deps.Store))
	api.Handle("DELETE /api/category-rules/{id}", handleDeleteCategoryRule(deps.Store))
	api.Handle("GET /api/overview", handleOverview(deps.Store))
	api.Handle("POST /api/transactions", handleCreateTransaction(deps.Store))
	api.Handle("POST /api/transactions/batch", handleBatchTransactions(deps.Store))
	api.Handle("GET /api/transactions", handleListTransactions(deps.Store))
	api.Handle("GET /api/transactions/{id}", handleGetTransaction(deps.Store))
	api.Handle("PUT /api/transactions/{id}", handleUpdateTransaction(deps.Store))
	api.Handle("DELETE /api/transactions/{id}", handleDeleteTransaction(deps.Store))
	api.Handle("PATCH /api/transactions/bulk", handleBulkUpdateTransactions(deps.Store))
	api.Handle("GET /api/pockets", handleListPockets(deps.Store))
	api.Handle("POST /api/pockets", handleCreatePocket(deps.Store))
	api.Handle("PUT /api/pockets/{id}", handleUpdatePocket(deps.Store))
	api.Handle("DELETE /api/pockets/{id}", handleDeletePocket(deps.Store))
	api.Handle("GET /api/slips/engines", handleSlipEngines(deps.SlipReader, deps.SlipAIReader))
	api.Handle("POST /api/slips/read", handleReadSlip(deps.SlipReader, deps.SlipAIReader))
	api.Handle("GET /api/export", handleExport(deps.Store))

	mux.Handle("/api/", withAPISecurityHeaders(requireAuth(deps.Auth)(api)))

	return withCORS(deps.WebOrigin, mux)
}

func withAPISecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// withCORS อนุญาตเฉพาะ origin เดียวที่ตั้งค่าไว้ ไม่ใช้ "*" เพราะ endpoint พวกนี้ต้องแนบ
// Authorization header เสมอ ซึ่งสเปก CORS ห้ามใช้ "*" ร่วมกับ credential แบบนั้นอยู่แล้ว
//
// ห่ออยู่นอกสุดของ mux (ก่อนถึง requireAuth) เพราะ preflight (OPTIONS) ของเบราว์เซอร์
// ไม่แนบ Authorization header มาด้วย ถ้าปล่อยให้ requireAuth เห็นก่อนจะโดนปฏิเสธ 401 เสมอ
func withCORS(allowedOrigin string, next http.Handler) http.Handler {
	allowed := make(map[string]struct{})
	for _, raw := range strings.Split(allowedOrigin, ",") {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			allowed[trimmed] = struct{}{}
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		// คำตอบต่างกันตาม Origin ที่ส่งมา — ต้องบอกแคชตัวกลางไม่ให้เอาคำตอบของ origin หนึ่ง
		// ไปเสิร์ฟให้อีก origin หนึ่ง ตั้งเสมอแม้ origin จะไม่ผ่านก็ตาม
		w.Header().Set("Vary", "Origin")
		if _, ok := allowed[origin]; ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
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
			writeError(w, http.StatusUnauthorized, "ต้องยืนยันตัวตนก่อนใช้งาน")
		})
	}
}

func handleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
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
