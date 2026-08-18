// Package httpapi แปลง HTTP request เป็นการเรียก logic แล้วแปลงผลกลับเป็น HTTP response
// ไม่มี SQL อยู่ใน package นี้
package httpapi

import "net/http"

// Deps คือสิ่งที่ handler ต้องใช้ ประกอบมาจาก main
// task ถัด ๆ ไปจะเติมฟิลด์เข้ามาที่นี่
type Deps struct{}

func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}
