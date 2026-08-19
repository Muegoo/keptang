package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Muegoo/slipjot/backend/internal/auth"
	"github.com/Muegoo/slipjot/backend/internal/money"
	"github.com/Muegoo/slipjot/backend/internal/store"
	"github.com/google/uuid"
)

// transactionInput คือรูปแบบ JSON ที่รับเข้ามาสร้างหรือแก้รายการ
//
// amount เป็นข้อความไม่ใช่ตัวเลข เพราะตัวเลขใน JSON ถูกอ่านเป็น float64
// ซึ่งทำให้ 250.50 กลายเป็น 250.49999... ได้ การรับเป็นข้อความแล้วแปลงเองปลอดภัยกว่า
type transactionInput struct {
	OccurredAt       time.Time `json:"occurred_at"`
	Amount           string    `json:"amount"`
	Direction        string    `json:"direction"`
	CategoryID       *string   `json:"category_id"`
	CounterpartyName string    `json:"counterparty_name"`
	Note             string    `json:"note"`
}

// toNewTransaction ตรวจความถูกต้องแล้วแปลงเป็นโครงสร้างที่ store รับ
func (in transactionInput) toNewTransaction() (store.NewTransaction, string) {
	if in.OccurredAt.IsZero() {
		return store.NewTransaction{}, "ต้องระบุ occurred_at"
	}
	if in.Direction != "income" && in.Direction != "expense" {
		return store.NewTransaction{}, "direction ต้องเป็น income หรือ expense"
	}

	amount, err := money.ParseBaht(in.Amount)
	if err != nil {
		return store.NewTransaction{}, "amount ไม่ถูกรูปแบบ ต้องเป็นเลขบาททศนิยมไม่เกินสองตำแหน่ง"
	}
	if amount == 0 {
		return store.NewTransaction{}, "amount ต้องมากกว่าศูนย์"
	}

	var categoryID *uuid.UUID
	if in.CategoryID != nil && *in.CategoryID != "" {
		parsed, err := uuid.Parse(*in.CategoryID)
		if err != nil {
			return store.NewTransaction{}, "category_id ไม่ถูกรูปแบบ"
		}
		categoryID = &parsed
	}

	return store.NewTransaction{
		OccurredAt:       in.OccurredAt.UTC(),
		AmountSatang:     amount,
		Direction:        in.Direction,
		CategoryID:       categoryID,
		CounterpartyName: in.CounterpartyName,
		Note:             in.Note,
	}, ""
}

// transactionJSON แปลงรายการเป็น JSON โดยส่ง amount กลับเป็นข้อความเสมอ
func transactionJSON(t store.Transaction) map[string]any {
	out := map[string]any{
		"id":                t.ID.String(),
		"occurred_at":       t.OccurredAt.UTC().Format(time.RFC3339),
		"amount":            t.AmountSatang.String(),
		"direction":         t.Direction,
		"counterparty_name": t.CounterpartyName,
		"note":              t.Note,
		"source":            t.Source,
		"category_id":       nil,
	}
	if t.CategoryID != nil {
		out["category_id"] = t.CategoryID.String()
	}
	return out
}

func handleCreateTransaction(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		var in transactionInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeError(w, http.StatusBadRequest, "อ่าน JSON ไม่ได้")
			return
		}

		newTx, problem := in.toNewTransaction()
		if problem != "" {
			writeError(w, http.StatusBadRequest, problem)
			return
		}

		created, err := st.CreateTransaction(r.Context(), user.ID, newTx)
		if errors.Is(err, store.ErrCategoryNotFound) {
			writeError(w, http.StatusBadRequest, "category_id ไม่ถูกต้อง")
			return
		}
		if err != nil {
			log.Printf("สร้างรายการไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		writeJSON(w, http.StatusCreated, transactionJSON(created))
	}
}

func handleListTransactions(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		filter, problem := parseTransactionFilter(r)
		if problem != "" {
			writeError(w, http.StatusBadRequest, problem)
			return
		}

		list, err := st.ListTransactions(r.Context(), user.ID, filter)
		if err != nil {
			log.Printf("อ่านรายการไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		out := make([]map[string]any, 0, len(list))
		for _, t := range list {
			out = append(out, transactionJSON(t))
		}
		writeJSON(w, http.StatusOK, map[string]any{"transactions": out})
	}
}

func handleUpdateTransaction(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "id ไม่ถูกรูปแบบ")
			return
		}

		var in transactionInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeError(w, http.StatusBadRequest, "อ่าน JSON ไม่ได้")
			return
		}

		newTx, problem := in.toNewTransaction()
		if problem != "" {
			writeError(w, http.StatusBadRequest, problem)
			return
		}

		updated, err := st.UpdateTransaction(r.Context(), user.ID, id, newTx)
		if errors.Is(err, store.ErrCategoryNotFound) {
			writeError(w, http.StatusBadRequest, "category_id ไม่ถูกต้อง")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "ไม่พบรายการนี้")
			return
		}
		if err != nil {
			log.Printf("แก้รายการไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		writeJSON(w, http.StatusOK, transactionJSON(updated))
	}
}

func handleDeleteTransaction(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "id ไม่ถูกรูปแบบ")
			return
		}

		err = st.DeleteTransaction(r.Context(), user.ID, id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "ไม่พบรายการนี้")
			return
		}
		if err != nil {
			log.Printf("ลบรายการไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// parseTransactionFilter อ่านช่วงวันจาก query string
// from และ to เป็นเวลาแบบ RFC3339 เช่น 2026-08-01T00:00:00Z
func parseTransactionFilter(r *http.Request) (store.TransactionFilter, string) {
	var f store.TransactionFilter

	if s := r.URL.Query().Get("from"); s != "" {
		parsed, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return f, "from ต้องเป็นเวลารูปแบบ RFC3339"
		}
		f.From = parsed
	}
	if s := r.URL.Query().Get("to"); s != "" {
		parsed, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return f, "to ต้องเป็นเวลารูปแบบ RFC3339"
		}
		f.To = parsed
	}
	return f, ""
}
