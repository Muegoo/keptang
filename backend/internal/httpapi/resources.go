package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/Muegoo/keptang/backend/internal/store"
	"github.com/google/uuid"
)

func resourceUser(w http.ResponseWriter, r *http.Request) (store.User, bool) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "ไม่พบผู้ใช้")
		return store.User{}, false
	}
	return user, true
}

func accountJSON(a store.Account) map[string]string {
	return map[string]string{"id": a.ID.String(), "name": a.Name, "kind": a.Kind, "balance": a.Balance.String()}
}

func accountInput(w http.ResponseWriter, r *http.Request) (store.Account, string) {
	var body struct {
		Name    string `json:"name"`
		Kind    string `json:"kind"`
		Balance string `json:"balance"`
	}
	if decodeJSONBody(w, r, &body, singleJSONLimit) != nil {
		return store.Account{}, "อ่าน JSON ไม่ได้"
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || len([]rune(body.Name)) > 80 {
		return store.Account{}, "name ต้องมีความยาว 1 ถึง 80 ตัวอักษร"
	}
	amount, err := money.ParseBaht(body.Balance)
	if err != nil || int64(amount) > store.MaxSafeSatang {
		return store.Account{}, "balance ต้องเป็นจำนวนไม่ติดลบและไม่เกินขอบเขต"
	}
	return store.Account{Name: body.Name, Kind: body.Kind, Balance: amount}, ""
}

func handleListAccounts(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		list, err := st.ListAccounts(r.Context(), u.ID)
		if err != nil {
			log.Printf("อ่านบัญชีไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		out := make([]map[string]string, 0, len(list))
		for _, a := range list {
			out = append(out, accountJSON(a))
		}
		writeJSON(w, 200, map[string]any{"accounts": out})
	}
}
func handleCreateAccount(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		in, msg := accountInput(w, r)
		if msg != "" {
			writeError(w, 400, msg)
			return
		}
		a, err := st.CreateAccount(r.Context(), u.ID, in)
		if errors.Is(err, store.ErrOverflow) {
			writeError(w, 409, "ยอดรวมบัญชีเกินขอบเขต")
			return
		}
		if errors.Is(err, store.ErrInvalidAccount) {
			writeError(w, 400, "บัญชีไม่ถูกต้อง")
			return
		}
		if err != nil {
			log.Printf("สร้างบัญชีไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		writeJSON(w, 201, accountJSON(a))
	}
}
func handleUpdateAccount(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, 400, "id ไม่ถูกรูปแบบ")
			return
		}
		in, msg := accountInput(w, r)
		if msg != "" {
			writeError(w, 400, msg)
			return
		}
		a, err := st.UpdateAccount(r.Context(), u.ID, id, in)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, 404, "ไม่พบบัญชีนี้")
			return
		}
		if errors.Is(err, store.ErrOverflow) {
			writeError(w, 409, "ยอดรวมบัญชีเกินขอบเขต")
			return
		}
		if errors.Is(err, store.ErrConflict) {
			writeError(w, 409, "เปลี่ยนประเภทบัญชีที่มีรายการอ้างอิงไม่ได้")
			return
		}
		if errors.Is(err, store.ErrInvalidAccount) {
			writeError(w, 400, "บัญชีไม่ถูกต้อง")
			return
		}
		if err != nil {
			log.Printf("แก้บัญชีไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		writeJSON(w, 200, accountJSON(a))
	}
}
func handleDeleteAccount(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, 400, "id ไม่ถูกรูปแบบ")
			return
		}
		err = st.DeleteAccount(r.Context(), u.ID, id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, 404, "ไม่พบบัญชีนี้")
			return
		}
		if errors.Is(err, store.ErrAccountReferenced) {
			writeError(w, 409, "บัญชียังมีรายการอ้างอิง")
			return
		}
		if err != nil {
			log.Printf("ลบบัญชีไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		w.WriteHeader(204)
	}
}

func handleGetSettings(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		v, err := st.GetSettings(r.Context(), u.ID)
		if err != nil {
			log.Printf("อ่าน settings ไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		writeJSON(w, 200, settingsJSON(v))
	}
}
func settingsJSON(v store.Settings) map[string]any {
	return map[string]any{
		"hide_balances":  v.HideBalances,
		"show_decimals":  v.ShowDecimals,
		"goal":           v.Goal.String(),
		"monthly_budget": v.MonthlyBudget.String(),
	}
}
func handlePutSettings(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		var body struct {
			Hide          *bool   `json:"hide_balances"`
			Decimals      *bool   `json:"show_decimals"`
			Goal          string  `json:"goal"`
			MonthlyBudget *string `json:"monthly_budget"`
		}
		if decodeJSONBody(w, r, &body, singleJSONLimit) != nil {
			writeError(w, 400, "อ่าน JSON ไม่ได้")
			return
		}
		goal, err := money.ParseBaht(body.Goal)
		if err != nil || int64(goal) > store.MaxSafeSatang {
			writeError(w, 400, "goal ต้องเป็นจำนวนไม่ติดลบและไม่เกินขอบเขต")
			return
		}
		if body.Hide == nil || body.Decimals == nil {
			writeError(w, 400, "ต้องระบุ hide_balances, show_decimals และ goal")
			return
		}
		var monthlyBudget money.Satang
		if body.MonthlyBudget != nil && *body.MonthlyBudget != "" {
			parsed, err := money.ParseBaht(*body.MonthlyBudget)
			if err != nil || int64(parsed) > store.MaxSafeSatang {
				writeError(w, 400, "monthly_budget ต้องเป็นจำนวนไม่ติดลบและไม่เกินขอบเขต")
				return
			}
			monthlyBudget = parsed
		} else {
			if existing, err := st.GetSettings(r.Context(), u.ID); err == nil {
				monthlyBudget = existing.MonthlyBudget
			}
		}
		v := store.Settings{HideBalances: *body.Hide, ShowDecimals: *body.Decimals, Goal: goal, MonthlyBudget: monthlyBudget}
		if err = st.PutSettings(r.Context(), u.ID, v); err != nil {
			log.Printf("บันทึก settings ไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		writeJSON(w, 200, settingsJSON(v))
	}
}

func ruleJSON(v store.CategoryRule) map[string]string {
	return map[string]string{"id": v.ID.String(), "counterparty_name": v.CounterpartyName, "direction": v.Direction, "category_id": v.CategoryID.String()}
}
func handleListCategoryRules(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		list, err := st.ListCategoryRules(r.Context(), u.ID)
		if err != nil {
			log.Printf("อ่าน category rules ไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		out := make([]map[string]string, 0, len(list))
		for _, v := range list {
			out = append(out, ruleJSON(v))
		}
		writeJSON(w, 200, map[string]any{"rules": out})
	}
}
func parseRule(w http.ResponseWriter, r *http.Request) (store.CategoryRule, string) {
	var body struct {
		Name       string `json:"counterparty_name"`
		Direction  string `json:"direction"`
		CategoryID string `json:"category_id"`
	}
	if decodeJSONBody(w, r, &body, singleJSONLimit) != nil {
		return store.CategoryRule{}, "อ่าน JSON ไม่ได้"
	}
	id, err := uuid.Parse(body.CategoryID)
	if err != nil {
		return store.CategoryRule{}, "category_id ไม่ถูกรูปแบบ"
	}
	return store.CategoryRule{CounterpartyName: body.Name, Direction: body.Direction, CategoryID: id}, ""
}
func handleCreateCategoryRule(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		in, msg := parseRule(w, r)
		if msg != "" {
			writeError(w, 400, msg)
			return
		}
		out, err := st.SaveCategoryRule(r.Context(), u.ID, uuid.Nil, in)
		writeRuleError(w, err)
		if err == nil {
			writeJSON(w, 201, ruleJSON(out))
		}
	}
}
func handleUpdateCategoryRule(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, 400, "id ไม่ถูกรูปแบบ")
			return
		}
		if id == uuid.Nil {
			writeError(w, http.StatusNotFound, "ไม่พบกฎนี้")
			return
		}
		in, msg := parseRule(w, r)
		if msg != "" {
			writeError(w, 400, msg)
			return
		}
		out, err := st.SaveCategoryRule(r.Context(), u.ID, id, in)
		writeRuleError(w, err)
		if err == nil {
			writeJSON(w, 200, ruleJSON(out))
		}
	}
}
func handleDeleteCategoryRule(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeError(w, 400, "id ไม่ถูกรูปแบบ")
			return
		}
		err = st.DeleteCategoryRule(r.Context(), u.ID, id)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, 404, "ไม่พบกฎนี้")
			return
		}
		if err != nil {
			log.Printf("ลบ category rule ไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		w.WriteHeader(204)
	}
}
func writeRuleError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, 404, "ไม่พบกฎนี้")
		return
	}
	if errors.Is(err, store.ErrCategoryNotFound) || errors.Is(err, store.ErrCategoryKindMismatch) || errors.Is(err, store.ErrInvalidRule) {
		writeError(w, 400, "กฎหรือหมวดหมู่ไม่ถูกต้อง")
		return
	}
	if errors.Is(err, store.ErrDuplicateRule) {
		writeError(w, 409, "มีกฎสำหรับชื่อและประเภทรายการนี้แล้ว")
		return
	}
	log.Printf("บันทึก category rule ไม่สำเร็จ: %v", err)
	writeError(w, 500, "ระบบขัดข้อง")
}

func handleOverview(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		months := 6
		if raw := r.URL.Query().Get("months"); raw != "" {
			switch raw {
			case "3", "6", "12":
				months = int(raw[0] - '0')
				if raw == "12" {
					months = 12
				}
			default:
				writeError(w, 400, "months ต้องเป็น 3, 6 หรือ 12")
				return
			}
		}
		v, err := st.Overview(r.Context(), u.ID, months)
		if err != nil {
			log.Printf("อ่าน overview ไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		history := make([]map[string]string, 0, len(v.History))
		for _, p := range v.History {
			history = append(history, map[string]string{"month": p.Month, "net_worth": p.NetWorth})
		}
		writeJSON(w, 200, map[string]any{"assets": v.Assets, "liabilities": v.Liabilities, "net_worth": v.NetWorth, "monthly_change": v.MonthlyChange, "income": v.Income, "expense": v.Expense, "goal": v.Goal, "history": history, "preferences": map[string]bool{"hide_balances": v.HideBalances, "show_decimals": v.ShowDecimals}})
	}
}

func handleBatchTransactions(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := resourceUser(w, r)
		if !ok {
			return
		}
		var body struct {
			Transactions []transactionInput `json:"transactions"`
		}
		if decodeJSONBody(w, r, &body, batchJSONLimit) != nil {
			writeError(w, 400, "อ่าน JSON ไม่ได้")
			return
		}
		if len(body.Transactions) < 1 || len(body.Transactions) > 30 {
			writeError(w, 400, "transactions ต้องมี 1 ถึง 30 รายการ")
			return
		}
		drafts := make([]store.TransactionDraft, 0, len(body.Transactions))
		for _, item := range body.Transactions {
			in, msg := item.toNewTransaction()
			if msg != "" {
				writeError(w, 400, msg)
				return
			}
			drafts = append(drafts, store.TransactionDraft{Transaction: in, RememberCategory: item.RememberCategory})
		}
		created, err := st.CreateTransactionBatch(r.Context(), u.ID, drafts)
		if errors.Is(err, store.ErrInsufficientFunds) {
			writeError(w, 409, "ยอดเงินในบัญชีไม่เพียงพอ")
			return
		}
		if errors.Is(err, store.ErrOverflow) {
			writeError(w, 409, "ยอดรวมบัญชีเกินขอบเขต")
			return
		}
		if errors.Is(err, store.ErrCategoryNotFound) || errors.Is(err, store.ErrCategoryKindMismatch) || errors.Is(err, store.ErrInvalidAccount) || errors.Is(err, store.ErrInvalidRule) {
			writeError(w, 400, "รายการหรือกฎไม่ถูกต้อง")
			return
		}
		if err != nil {
			log.Printf("บันทึก batch ไม่สำเร็จ: %v", err)
			writeError(w, 500, "ระบบขัดข้อง")
			return
		}
		out := make([]map[string]any, 0, len(created))
		for _, tx := range created {
			out = append(out, transactionJSON(tx))
		}
		writeJSON(w, 201, map[string]any{"transactions": out})
	}
}
