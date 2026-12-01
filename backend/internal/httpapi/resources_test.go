package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/Muegoo/keptang/backend/internal/store"
	"github.com/google/uuid"
)

func TestBatchTransactionsHTTPIsAtomicAndReturnsAccountLinks(t *testing.T) {
	router, user, st := newTestAPI(t)
	account, err := st.CreateAccount(context.Background(), user.ID, store.Account{Name: "เงินสด", Kind: "cash"})
	if err != nil {
		t.Fatal(err)
	}
	failed := fmt.Sprintf(`{"transactions":[{"occurred_at":%q,"amount":"5.00","direction":"income","account_id":%q},{"occurred_at":%q,"amount":"10.00","direction":"expense","account_id":%q}]}`, time.Now().UTC().Format(time.RFC3339), account.ID.String(), time.Now().UTC().Format(time.RFC3339), account.ID.String())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions/batch", strings.NewReader(failed)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("invalid batch status=%d body=%s; want 409", rec.Code, rec.Body.String())
	}
	list, err := st.ListTransactions(context.Background(), user.ID, store.TransactionFilter{Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("failed batch left %d transactions", len(list))
	}
	good := fmt.Sprintf(`{"transactions":[{"occurred_at":%q,"amount":"5.00","direction":"income","account_id":%q},{"occurred_at":%q,"amount":"5.00","direction":"expense","account_id":%q}]}`, time.Now().UTC().Format(time.RFC3339), account.ID.String(), time.Now().UTC().Format(time.RFC3339), account.ID.String())
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions/batch", strings.NewReader(good)))
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"transactions":[`) || !strings.Contains(rec.Body.String(), `"account_id":"`+account.ID.String()+`"`) {
		t.Fatalf("successful batch status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestSettingsAndOverviewReturnDecimalStrings(t *testing.T) {
	router, user, st := newTestAPI(t)
	account, err := st.CreateAccount(context.Background(), user.ID, store.Account{Name: "บัญชี", Kind: "bank", Balance: money.Satang(12550)})
	if err != nil {
		t.Fatal(err)
	}
	_ = account
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"goal":"0.00"`) || !strings.Contains(rec.Body.String(), `"show_decimals":true`) {
		t.Fatalf("settings status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(`{"hide_balances":true,"show_decimals":false,"goal":"100.00"}`)))
	if rec.Code != 200 {
		t.Fatalf("settings PUT status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/overview?months=3", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"assets":"125.50"`) || !strings.Contains(rec.Body.String(), `"goal":"100.00"`) || !strings.Contains(rec.Body.String(), `"hide_balances":true`) {
		t.Fatalf("overview status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestEmptyOverviewWorksBeforeAnyFinancialEvent(t *testing.T) {
	router, _, _ := newTestAPI(t)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("empty overview status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, want := range []string{`"assets":"0.00"`, `"net_worth":"0.00"`, `"monthly_change":null`, `"history":[]`, `"show_decimals":true`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("empty overview missing %s: %s", want, rec.Body.String())
		}
	}
}

func TestCategoryRuleEndpointsNormalizeAndRejectDuplicates(t *testing.T) {
	router, user, st := newTestAPI(t)
	category, err := st.CreateCategory(context.Background(), user.ID, "ของใช้", "expense")
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"counterparty_name":"  ร้าน   กาแฟ ","direction":"expense","category_id":%q}`, category.ID.String())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/category-rules", strings.NewReader(body)))
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"counterparty_name":"ร้าน กาแฟ"`) {
		t.Fatalf("rule create status=%d body=%s", rec.Code, rec.Body.String())
	}
	duplicate := fmt.Sprintf(`{"counterparty_name":"ร้าน กาแฟ","direction":"expense","category_id":%q}`, category.ID.String())
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/category-rules", strings.NewReader(duplicate)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate rule status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestNewJSONEndpointsRejectTrailingAndOversizedBodies(t *testing.T) {
	router, _, _ := newTestAPI(t)
	for _, body := range []string{`{"hide_balances":false,"show_decimals":true,"goal":"0"} {}`, strings.Repeat(" ", singleJSONLimit+1)} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body length %d status=%d; want 400", len(body), rec.Code)
		}
	}
}

func TestResourceHandlersRejectMissingAuthIdentity(t *testing.T) {
	router := NewRouter(Deps{Auth: func(next http.Handler) http.Handler { return next }})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/accounts", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth identity status=%d body=%s; want 401", rec.Code, rec.Body.String())
	}
}

func TestUpdateCategoryRuleZeroUUIDDoesNotCreate(t *testing.T) {
	router, user, st := newTestAPI(t)
	category, err := st.CreateCategory(context.Background(), user.ID, "อาหาร", "expense")
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"counterparty_name":"ร้าน","direction":"expense","category_id":%q}`, category.ID.String())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/category-rules/00000000-0000-0000-0000-000000000000", strings.NewReader(body)))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("zero UUID update status=%d body=%s", rec.Code, rec.Body.String())
	}
	rules, err := st.ListCategoryRules(context.Background(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 0 {
		t.Fatalf("zero UUID PUT created a rule: %+v", rules)
	}
}

func TestTransactionWriteConflictsReturn409AndInvalidMemory400(t *testing.T) {
	router, user, st := newTestAPI(t)
	empty, err := st.CreateAccount(context.Background(), user.ID, store.Account{Name: "ว่าง", Kind: "cash"})
	if err != nil {
		t.Fatal(err)
	}
	full, err := st.CreateAccount(context.Background(), user.ID, store.Account{Name: "เต็ม", Kind: "bank", Balance: money.Satang(store.MaxSafeSatang)})
	if err != nil {
		t.Fatal(err)
	}
	date := time.Now().UTC().Format(time.RFC3339)
	cases := []struct {
		name, body string
		want       int
	}{{"insufficient", fmt.Sprintf(`{"occurred_at":%q,"amount":"1.00","direction":"expense","account_id":%q}`, date, empty.ID.String()), http.StatusConflict}, {"overflow", fmt.Sprintf(`{"occurred_at":%q,"amount":"0.01","direction":"income","account_id":%q}`, date, full.ID.String()), http.StatusConflict}, {"invalid memory", fmt.Sprintf(`{"occurred_at":%q,"amount":"1.00","direction":"expense","remember_category":true}`, date), http.StatusBadRequest}, {"invalid source", fmt.Sprintf(`{"occurred_at":%q,"amount":"1.00","direction":"income","source":"untrusted"}`, date), http.StatusBadRequest}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(tc.body)))
			if rec.Code != tc.want {
				t.Fatalf("status=%d body=%s; want %d", rec.Code, rec.Body.String(), tc.want)
			}
		})
	}
	list, err := st.ListTransactions(context.Background(), user.ID, store.TransactionFilter{Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("failed transaction writes persisted %d rows", len(list))
	}
}

func TestDeleteSpentIncomeReturns409AndPreservesRows(t *testing.T) {
	router, user, st := newTestAPI(t)
	a, err := st.CreateAccount(context.Background(), user.ID, store.Account{Name: "เงินสด", Kind: "cash"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	income, err := st.CreateTransaction(context.Background(), user.ID, store.NewTransaction{OccurredAt: now, AmountSatang: money.Satang(100), Direction: "income", AccountID: &a.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.CreateTransaction(context.Background(), user.ID, store.NewTransaction{OccurredAt: now, AmountSatang: money.Satang(100), Direction: "expense", AccountID: &a.ID}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/transactions/"+income.ID.String(), nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete status=%d body=%s; want 409", rec.Code, rec.Body.String())
	}
	if _, err = st.GetTransaction(context.Background(), user.ID, income.ID); err != nil {
		t.Fatalf("income row should remain after rollback: %v", err)
	}
}

func TestAccountAndRuleEndpointsAreTenantScoped(t *testing.T) {
	router, alice, st := newTestAPI(t)
	ctx := context.Background()
	bob, _, err := st.EnsureUser(ctx, "U-resources-bob", "Bob")
	if err != nil {
		t.Fatal(err)
	}
	bobAccount, err := st.CreateAccount(ctx, bob.ID, store.Account{Name: "Bob", Kind: "cash", Balance: money.Satang(700)})
	if err != nil {
		t.Fatal(err)
	}
	bobCategory, err := st.CreateCategory(ctx, bob.ID, "อาหาร Bob", "expense")
	if err != nil {
		t.Fatal(err)
	}
	rule, err := st.SaveCategoryRule(ctx, bob.ID, uuid.Nil, store.CategoryRule{CounterpartyName: "ร้าน Bob", Direction: "expense", CategoryID: bobCategory.ID})
	if err != nil {
		t.Fatal(err)
	}
	accountBody := `{"name":"แก้บัญชี","kind":"cash","balance":"1.00"}`
	for _, tc := range []struct {
		method, path string
		body         string
	}{{http.MethodPut, "/api/accounts/" + bobAccount.ID.String(), accountBody}, {http.MethodDelete, "/api/accounts/" + bobAccount.ID.String(), ""}, {http.MethodPut, "/api/category-rules/" + rule.ID.String(), fmt.Sprintf(`{"counterparty_name":"แก้","direction":"expense","category_id":%q}`, bobCategory.ID.String())}, {http.MethodDelete, "/api/category-rules/" + rule.ID.String(), ""}} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s status=%d body=%s; want 404", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
	bobRouter := NewRouter(Deps{Store: st, Auth: stubAuth(bob)})
	rec := httptest.NewRecorder()
	bobRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"hide_balances":false`) {
		t.Fatalf("Bob settings leaked Alice settings: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if err = st.PutSettings(ctx, alice.ID, store.Settings{HideBalances: true, ShowDecimals: false, Goal: money.Satang(100)}); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	bobRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/overview", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"assets":"7.00"`) || !strings.Contains(rec.Body.String(), `"hide_balances":false`) {
		t.Fatalf("Bob overview leaked Alice preferences or balance: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestReferencedAccountCannotChangeKindOrBeDeleted(t *testing.T) {
	router, user, st := newTestAPI(t)
	ctx := context.Background()
	a, err := st.CreateAccount(ctx, user.ID, store.Account{Name: "เงินสด", Kind: "cash", Balance: money.Satang(200)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.CreateTransaction(ctx, user.ID, store.NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "expense", AccountID: &a.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err = st.UpdateAccount(ctx, user.ID, a.ID, store.Account{Name: "ทอง", Kind: "gold", Balance: money.Satang(100)}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("referenced kind change error=%v; want conflict", err)
	}
	if err = st.DeleteAccount(ctx, user.ID, a.ID); !errors.Is(err, store.ErrAccountReferenced) {
		t.Fatalf("referenced deletion error=%v; want account referenced", err)
	}
	updateBody := `{"name":"ทอง","kind":"gold","balance":"1.00"}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/accounts/"+a.ID.String(), strings.NewReader(updateBody)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("referenced kind change status=%d body=%s; want 409", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/accounts/"+a.ID.String(), nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("referenced account delete status=%d body=%s; want 409", rec.Code, rec.Body.String())
	}
}
