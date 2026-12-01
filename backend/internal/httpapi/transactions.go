package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/Muegoo/keptang/backend/internal/store"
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
	AccountID        *string   `json:"account_id"`
	ToAccountID      *string   `json:"to_account_id"`
	Source           string    `json:"source"`
	RememberCategory bool      `json:"remember_category"`
}

// toNewTransaction ตรวจความถูกต้องแล้วแปลงเป็นโครงสร้างที่ store รับ
func (in transactionInput) toNewTransaction() (store.NewTransaction, string) {
	if in.OccurredAt.IsZero() {
		return store.NewTransaction{}, "ต้องระบุ occurred_at"
	}
	if in.Direction != "income" && in.Direction != "expense" && in.Direction != "transfer" {
		return store.NewTransaction{}, "direction ต้องเป็น income, expense หรือ transfer"
	}

	amount, err := money.ParseBaht(in.Amount)
	if err != nil {
		return store.NewTransaction{}, "amount ไม่ถูกรูปแบบ ต้องเป็นเลขบาททศนิยมไม่เกินสองตำแหน่ง"
	}
	if amount == 0 || int64(amount) > store.MaxSafeSatang {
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
	accountID, problem := parseOptionalUUID(in.AccountID, "account_id")
	if problem != "" {
		return store.NewTransaction{}, problem
	}
	toAccountID, problem := parseOptionalUUID(in.ToAccountID, "to_account_id")
	if problem != "" {
		return store.NewTransaction{}, problem
	}
	if in.Source != "" && in.Source != "manual" && in.Source != "document" {
		return store.NewTransaction{}, "source ต้องเป็น manual หรือ document"
	}

	return store.NewTransaction{
		OccurredAt:       in.OccurredAt.UTC(),
		AmountSatang:     amount,
		Direction:        in.Direction,
		CategoryID:       categoryID,
		CounterpartyName: in.CounterpartyName,
		Note:             in.Note,
		AccountID:        accountID,
		ToAccountID:      toAccountID,
		Source:           in.Source,
		RememberCategory: in.RememberCategory,
	}, ""
}

func parseOptionalUUID(raw *string, field string) (*uuid.UUID, string) {
	if raw == nil || *raw == "" {
		return nil, ""
	}
	id, err := uuid.Parse(*raw)
	if err != nil {
		return nil, field + " ไม่ถูกรูปแบบ"
	}
	return &id, ""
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
		"account_id":        nil,
		"to_account_id":     nil,
	}
	if t.CategoryID != nil {
		out["category_id"] = t.CategoryID.String()
	}
	if t.AccountID != nil {
		out["account_id"] = t.AccountID.String()
	}
	if t.ToAccountID != nil {
		out["to_account_id"] = t.ToAccountID.String()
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
		if err := decodeJSONBody(w, r, &in, singleJSONLimit); err != nil {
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
		if errors.Is(err, store.ErrCategoryKindMismatch) {
			writeError(w, http.StatusBadRequest, "ประเภทหมวดหมู่ไม่ตรงกับประเภทของรายการ")
			return
		}
		if errors.Is(err, store.ErrInsufficientFunds) {
			writeError(w, http.StatusConflict, "ยอดเงินในบัญชีไม่เพียงพอ")
			return
		}
		if errors.Is(err, store.ErrOverflow) {
			writeError(w, http.StatusConflict, "ยอดรวมบัญชีเกินขอบเขต")
			return
		}
		if errors.Is(err, store.ErrInvalidRule) {
			writeError(w, http.StatusBadRequest, "remember_category ไม่ถูกต้อง")
			return
		}
		if errors.Is(err, store.ErrInvalidAccount) {
			writeError(w, http.StatusBadRequest, "บัญชีหรือยอดเงินไม่ถูกต้อง")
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

func handleGetTransaction(st *store.Store) http.HandlerFunc {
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

		tx, err := st.GetTransaction(r.Context(), user.ID, id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "ไม่พบรายการนี้")
			return
		}
		if err != nil {
			log.Printf("อ่านรายการไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		writeJSON(w, http.StatusOK, transactionJSON(tx))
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
		if err := decodeJSONBody(w, r, &in, singleJSONLimit); err != nil {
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
		if errors.Is(err, store.ErrCategoryKindMismatch) {
			writeError(w, http.StatusBadRequest, "ประเภทหมวดหมู่ไม่ตรงกับประเภทของรายการ")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "ไม่พบรายการนี้")
			return
		}
		if errors.Is(err, store.ErrInsufficientFunds) {
			writeError(w, http.StatusConflict, "ยอดเงินในบัญชีไม่เพียงพอ")
			return
		}
		if errors.Is(err, store.ErrOverflow) {
			writeError(w, http.StatusConflict, "ยอดรวมบัญชีเกินขอบเขต")
			return
		}
		if errors.Is(err, store.ErrInvalidRule) {
			writeError(w, http.StatusBadRequest, "remember_category ไม่ถูกต้อง")
			return
		}
		if errors.Is(err, store.ErrInvalidAccount) {
			writeError(w, http.StatusBadRequest, "บัญชีหรือยอดเงินไม่ถูกต้อง")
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
		if errors.Is(err, store.ErrInsufficientFunds) {
			writeError(w, http.StatusConflict, "ยอดเงินในบัญชีไม่เพียงพอ")
			return
		}
		if errors.Is(err, store.ErrOverflow) {
			writeError(w, http.StatusConflict, "ยอดรวมบัญชีเกินขอบเขต")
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

func handleBulkUpdateTransactions(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFrom(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
			return
		}

		// category_id เป็น json.RawMessage เพื่อแยกสามกรณีให้ออกจากกัน:
		//   ไม่มีคีย์เลย   = ไม่แตะหมวดหมู่
		//   เป็น null      = ล้างหมวดหมู่ทิ้ง
		//   เป็นข้อความ    = ตั้งเป็นหมวดหมู่นั้น
		var body struct {
			IDs []string `json:"ids"`
			Set struct {
				CategoryID json.RawMessage `json:"category_id"`
				Note       *string         `json:"note"`
			} `json:"set"`
		}
		if err := decodeJSONBody(w, r, &body, singleJSONLimit); err != nil {
			writeError(w, http.StatusBadRequest, "อ่าน JSON ไม่ได้")
			return
		}
		if len(body.IDs) == 0 {
			writeError(w, http.StatusBadRequest, "ต้องระบุ ids อย่างน้อยหนึ่งตัว")
			return
		}

		ids := make([]uuid.UUID, 0, len(body.IDs))
		for _, raw := range body.IDs {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				writeError(w, http.StatusBadRequest, "ids มีค่าที่ไม่ใช่ uuid")
				return
			}
			ids = append(ids, parsed)
		}

		var change store.BulkChange
		if len(body.Set.CategoryID) > 0 {
			change.SetCategory = true
			if string(body.Set.CategoryID) != "null" {
				var raw string
				if err := json.Unmarshal(body.Set.CategoryID, &raw); err != nil {
					writeError(w, http.StatusBadRequest, "category_id ไม่ถูกรูปแบบ")
					return
				}
				parsed, err := uuid.Parse(raw)
				if err != nil {
					writeError(w, http.StatusBadRequest, "category_id ไม่ใช่ uuid")
					return
				}
				change.CategoryID = &parsed
			}
		}
		if body.Set.Note != nil {
			change.SetNote = true
			change.Note = *body.Set.Note
		}
		if !change.SetCategory && !change.SetNote {
			writeError(w, http.StatusBadRequest, "ต้องระบุใน set ว่าจะแก้อะไร")
			return
		}

		updated, err := st.BulkUpdateTransactions(r.Context(), user.ID, ids, change)
		if errors.Is(err, store.ErrCategoryNotFound) {
			writeError(w, http.StatusBadRequest, "category_id ไม่ถูกต้อง")
			return
		}
		if errors.Is(err, store.ErrCategoryKindMismatch) {
			writeError(w, http.StatusBadRequest, "ประเภทหมวดหมู่ไม่ตรงกับประเภทของรายการ")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "มีรายการที่ไม่พบหรือไม่ใช่ของคุณ จึงไม่แก้อะไรเลย")
			return
		}
		if err != nil {
			log.Printf("แก้หลายรายการไม่สำเร็จ: %v", err)
			writeError(w, http.StatusInternalServerError, "ระบบขัดข้อง")
			return
		}

		writeJSON(w, http.StatusOK, map[string]int{"updated": updated})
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
