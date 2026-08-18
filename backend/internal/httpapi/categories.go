package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Muegoo/slipjot/backend/internal/auth"
	"github.com/Muegoo/slipjot/backend/internal/store"
)

func handleListCategories(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		categories, err := st.ListCategories(r.Context(), user.ID)
		if err != nil {
			log.Printf("อ่านหมวดหมู่ไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		out := make([]map[string]string, 0, len(categories))
		for _, c := range categories {
			out = append(out, map[string]string{
				"id":   c.ID.String(),
				"name": c.Name,
				"kind": c.Kind,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"categories": out})
	}
}

func handleCreateCategory(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		var body struct {
			Name string `json:"name"`
			Kind string `json:"kind"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "อ่าน JSON ไม่ได้")
			return
		}

		name := strings.TrimSpace(body.Name)
		if name == "" {
			writeError(w, http.StatusBadRequest, "ต้องระบุชื่อหมวดหมู่")
			return
		}
		if body.Kind != "income" && body.Kind != "expense" {
			writeError(w, http.StatusBadRequest, "kind ต้องเป็น income หรือ expense")
			return
		}

		category, err := st.CreateCategory(r.Context(), user.ID, name, body.Kind)
		if err != nil {
			log.Printf("สร้างหมวดหมู่ไม่สำเร็จ: %v", err)
			// ชื่อซ้ำเป็นความผิดของผู้ใช้ (400) — error อื่นทั้งหมด (คอนเนกชันหลุด, context
			// ถูกยกเลิก, ฐานข้อมูลล่ม ฯลฯ) เป็นความผิดของระบบ (500) ต้องแยกกันให้ status code
			// สื่อความจริง ไม่งั้นระบบ alert ที่ดู 5xx จะไม่เห็นเหตุการณ์เหล่านี้เลย
			if errors.Is(err, store.ErrDuplicateCategory) {
				writeError(w, http.StatusBadRequest, "สร้างหมวดหมู่ไม่ได้ อาจมีชื่อนี้อยู่แล้ว")
				return
			}
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{
			"id":   category.ID.String(),
			"name": category.Name,
			"kind": category.Kind,
		})
	}
}
