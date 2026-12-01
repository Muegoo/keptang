package store

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/google/uuid"
)

func TestAccountTransactionReversalAndOwnership(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	alice, _, err := s.EnsureUser(ctx, "U-finance-owner", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	bob, _, err := s.EnsureUser(ctx, "U-finance-other", "Bob")
	if err != nil {
		t.Fatal(err)
	}
	bobAccount, err := s.CreateAccount(ctx, bob.ID, Account{Name: "Bob cash", Kind: "cash", Balance: money.Satang(700)})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateAccount(ctx, alice.ID, Account{Name: "เงินสด", Kind: "cash", Balance: money.Satang(500)})
	if err != nil {
		t.Fatal(err)
	}
	amount := money.Satang(400)
	created, err := s.CreateTransaction(ctx, alice.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: amount, Direction: "expense", AccountID: &a.ID, Source: "document"})
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := s.GetTransaction(ctx, alice.ID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.AccountID == nil || *loaded.AccountID != a.ID {
		t.Fatalf("loaded account_id=%v; want %s", loaded.AccountID, a.ID)
	}
	listed, err := s.ListTransactions(ctx, alice.ID, TransactionFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].AccountID == nil || *listed[0].AccountID != a.ID {
		t.Fatalf("listed transaction account link=%+v", listed)
	}
	if _, err := s.CreateTransaction(ctx, bob.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: 1, Direction: "expense", AccountID: &a.ID}); !errors.Is(err, ErrInvalidAccount) {
		t.Fatalf("cross-user account error = %v", err)
	}
	if _, err := s.CreateTransaction(ctx, alice.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "transfer", AccountID: &a.ID, ToAccountID: &bobAccount.ID}); !errors.Is(err, ErrInvalidAccount) {
		t.Fatalf("cross-user transfer error=%v", err)
	}
	if _, err := s.CreateTransaction(ctx, alice.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "expense", CategoryID: func() *uuid.UUID { id := bobAccount.ID; return &id }(), AccountID: &a.ID}); !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("invalid category ref error=%v", err)
	}
	accounts, err := s.ListAccounts(ctx, alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if accounts[0].Balance != 100 {
		t.Fatalf("invalid refs changed account balance to %s", accounts[0].Balance)
	}
	updated, err := s.UpdateTransaction(ctx, alice.ID, created.ID, NewTransaction{OccurredAt: created.OccurredAt, AmountSatang: amount, Direction: "expense", AccountID: &a.ID, Note: "แก้บันทึก"})
	if err != nil || updated.Note != "แก้บันทึก" || updated.Source != "document" {
		t.Fatalf("note-only update: transaction=%+v err=%v", updated, err)
	}
	accounts, err = s.ListAccounts(ctx, alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := accounts[0].Balance; got != 100 {
		t.Fatalf("balance after note edit = %s; want 1.00", got)
	}
	if err = s.DeleteTransaction(ctx, alice.ID, created.ID); err != nil {
		t.Fatal(err)
	}
	accounts, err = s.ListAccounts(ctx, alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := accounts[0].Balance; got != 500 {
		t.Fatalf("balance after reversing expense = %s; want 5.00", got)
	}
}

func TestRememberCategoryPersistsNormalizedRuleAtomically(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-rule-learn", "User")
	if err != nil {
		t.Fatal(err)
	}
	category, err := s.CreateCategory(ctx, u.ID, "อาหาร", "expense")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "expense", CategoryID: &category.ID, CounterpartyName: "  ร้าน   กาแฟ ", RememberCategory: true})
	if err != nil {
		t.Fatal(err)
	}
	rules, err := s.ListCategoryRules(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || rules[0].CounterpartyName != "ร้าน กาแฟ" || rules[0].CategoryID != category.ID {
		t.Fatalf("learned rules=%+v", rules)
	}
	if err = s.DeleteTransaction(ctx, u.ID, tx.ID); err != nil {
		t.Fatal(err)
	}
	rules, err = s.ListCategoryRules(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 {
		t.Fatalf("deleting transaction should keep learned rule; rules=%+v", rules)
	}
}

func TestDeleteIncomeCannotOverdrawAndRollsBack(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-income-delete", "User")
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateAccount(ctx, u.ID, Account{Name: "บัญชี", Kind: "bank", Balance: 0})
	if err != nil {
		t.Fatal(err)
	}
	income, err := s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "income", AccountID: &a.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "expense", AccountID: &a.ID}); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteTransaction(ctx, u.ID, income.ID); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("delete income error = %v", err)
	}
	if _, err = s.GetTransaction(ctx, u.ID, income.ID); err != nil {
		t.Fatalf("income should remain after rollback: %v", err)
	}
}

func TestEditingSpentIncomeNoteDoesNotReverseBalance(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-spent-income", "User")
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateAccount(ctx, u.ID, Account{Name: "บัญชี", Kind: "bank"})
	if err != nil {
		t.Fatal(err)
	}
	income, err := s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "income", AccountID: &a.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(100), Direction: "expense", AccountID: &a.ID}); err != nil {
		t.Fatal(err)
	}
	updated, err := s.UpdateTransaction(ctx, u.ID, income.ID, NewTransaction{OccurredAt: income.OccurredAt, AmountSatang: income.AmountSatang, Direction: income.Direction, AccountID: &a.ID, Note: "แก้บันทึกหลังใช้เงินแล้ว"})
	if err != nil {
		t.Fatalf("note-only update on spent income failed: %v", err)
	}
	if updated.Source != "manual" {
		t.Fatalf("source=%q; want preserved manual", updated.Source)
	}
	accounts, err := s.ListAccounts(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if accounts[0].Balance != 0 {
		t.Fatalf("balance after note edit=%s; want 0.00", accounts[0].Balance)
	}
}

func TestTransactionBatchIsAtomicAndUsesDraftOrder(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-batch", "User")
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateAccount(ctx, u.ID, Account{Name: "เงินสด", Kind: "cash", Balance: money.Satang(1000)})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	drafts := []TransactionDraft{{Transaction: NewTransaction{OccurredAt: now, AmountSatang: money.Satang(500), Direction: "income", AccountID: &a.ID}}, {Transaction: NewTransaction{OccurredAt: now, AmountSatang: money.Satang(1500), Direction: "expense", AccountID: &a.ID}}}
	created, err := s.CreateTransactionBatch(ctx, u.ID, drafts)
	if err != nil || len(created) != 2 {
		t.Fatalf("funded batch created=%d err=%v", len(created), err)
	}
	accounts, err := s.ListAccounts(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if accounts[0].Balance != 0 {
		t.Fatalf("balance after ordered batch = %s; want 0.00", accounts[0].Balance)
	}
	bad := []TransactionDraft{{Transaction: NewTransaction{OccurredAt: now, AmountSatang: money.Satang(10), Direction: "income", AccountID: &a.ID}}, {Transaction: NewTransaction{OccurredAt: now, AmountSatang: money.Satang(20), Direction: "expense", AccountID: &a.ID}}}
	if _, err = s.CreateTransactionBatch(ctx, u.ID, bad); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("invalid batch error = %v", err)
	}
	list, err := s.ListTransactions(ctx, u.ID, TransactionFilter{Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("transaction count after rollback = %d; want 2", len(list))
	}
	accounts, err = s.ListAccounts(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if accounts[0].Balance != 0 {
		t.Fatalf("balance after rollback = %s; want 0.00", accounts[0].Balance)
	}
}

func TestConcurrentExpensesSerializeAgainstBalance(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-concurrent", "User")
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateAccount(ctx, u.ID, Account{Name: "เงินสด", Kind: "cash", Balance: money.Satang(1000)})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, e := s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: time.Now().UTC(), AmountSatang: money.Satang(800), Direction: "expense", AccountID: &a.ID})
			errs <- e
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	success, insufficient := 0, 0
	for e := range errs {
		if e == nil {
			success++
		} else if errors.Is(e, ErrInsufficientFunds) {
			insufficient++
		} else {
			t.Fatalf("unexpected concurrent error: %v", e)
		}
	}
	if success != 1 || insufficient != 1 {
		t.Fatalf("success=%d insufficient=%d; want 1 each", success, insufficient)
	}
	accounts, err := s.ListAccounts(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if accounts[0].Balance != 200 {
		t.Fatalf("balance after concurrent expenses=%s; want 2.00", accounts[0].Balance)
	}
}

func TestAccountOverflowAndOverviewHistory(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-history", "User")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateAccount(ctx, u.ID, Account{Name: "ใหญ่", Kind: "cash", Balance: money.Satang(MaxSafeSatang)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateAccount(ctx, u.ID, Account{Name: "เกิน", Kind: "bank", Balance: 1}); !errors.Is(err, ErrOverflow) {
		t.Fatalf("overflow create error = %v", err)
	}
	if _, err = s.UpdateAccount(ctx, u.ID, firstAccountID(t, s, u.ID), Account{Name: "ลดลง", Kind: "cash", Balance: money.Satang(1000)}); err != nil {
		t.Fatal(err)
	}
	view, err := s.Overview(ctx, u.ID, 6)
	if err != nil {
		t.Fatal(err)
	}
	if view.NetWorth != "10.00" || len(view.History) == 0 {
		t.Fatalf("overview net=%s history=%+v", view.NetWorth, view.History)
	}
	last := view.History[len(view.History)-1]
	if last.NetWorth != "10.00" {
		t.Fatalf("current history net worth=%s; want 10.00", last.NetWorth)
	}
	if view.MonthlyChange != nil {
		t.Fatalf("monthly_change=%v; want null without prior-month events", *view.MonthlyChange)
	}
}

func TestOverviewForNewUserHasEmptyHistoryAndDefaults(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-empty-overview", "User")
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.Overview(ctx, u.ID, 6)
	if err != nil {
		t.Fatal(err)
	}
	if view.Assets != "0.00" || view.Liabilities != "0.00" || view.NetWorth != "0.00" || view.Income != "0.00" || view.Expense != "0.00" || view.Goal != "0.00" {
		t.Fatalf("empty overview values=%+v", view)
	}
	if view.MonthlyChange != nil || len(view.History) != 0 || view.HideBalances || !view.ShowDecimals {
		t.Fatalf("empty overview defaults=%+v", view)
	}
	if _, err = s.CreateAccount(ctx, u.ID, Account{Name: "บัญชีเปล่า", Kind: "cash", Balance: 0}); err != nil {
		t.Fatal(err)
	}
	view, err = s.Overview(ctx, u.ID, 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.History) != 1 || view.History[0].NetWorth != "0.00" {
		t.Fatalf("zero-balance account should establish recorded history: %+v", view.History)
	}
}

func TestLegacyUnlinkedTransactionsNeverCreateBalanceEvents(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-unlinked", "User")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	tx, err := s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: now, AmountSatang: money.Satang(250), Direction: "expense"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateTransaction(ctx, u.ID, tx.ID, NewTransaction{OccurredAt: now, AmountSatang: money.Satang(250), Direction: "expense", Note: "แก้ไข"}); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteTransaction(ctx, u.ID, tx.ID); err != nil {
		t.Fatal(err)
	}
	view, err := s.Overview(ctx, u.ID, 6)
	if err != nil {
		t.Fatal(err)
	}
	if view.Assets != "0.00" || view.NetWorth != "0.00" || len(view.History) != 0 {
		t.Fatalf("legacy unlinked CRUD changed balances/history: %+v", view)
	}
}

func TestHistoryUsesUserTimezoneCarryForwardAndMutationTime(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	u, _, err := s.EnsureUser(ctx, "U-finance-history-timezone", "User")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB().ExecContext(ctx, `UPDATE users SET timezone='Asia/Bangkok' WHERE id=$1`, u.ID); err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(loc)
	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	old := current.AddDate(0, -4, 0)
	var accountID uuid.UUID
	if err = s.DB().QueryRowContext(ctx, `INSERT INTO accounts(user_id,name,kind,balance_satang) VALUES($1,'history account','cash',1500) RETURNING id`, u.ID).Scan(&accountID); err != nil {
		t.Fatal(err)
	}
	for _, event := range []struct {
		at    time.Time
		delta int64
	}{{old, 1000}, {current.Add(-time.Nanosecond), 250}, {current, 250}} {
		if _, err = s.DB().ExecContext(ctx, `INSERT INTO financial_events(user_id,recorded_at,net_worth_delta) VALUES($1,$2,$3)`, u.ID, event.at, event.delta); err != nil {
			t.Fatal(err)
		}
	}
	view, err := s.Overview(ctx, u.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.History) != 3 {
		t.Fatalf("carry-forward history=%+v; want 3 months", view.History)
	}
	wantMonths := []string{current.AddDate(0, -2, 0).Format("2006-01"), current.AddDate(0, -1, 0).Format("2006-01"), current.Format("2006-01")}
	wantValues := []string{"10.00", "12.50", "15.00"}
	for i := range wantMonths {
		if view.History[i].Month != wantMonths[i] || view.History[i].NetWorth != wantValues[i] {
			t.Errorf("history[%d]=%+v; want %s %s", i, view.History[i], wantMonths[i], wantValues[i])
		}
	}
	if view.MonthlyChange == nil || *view.MonthlyChange != "2.50" {
		t.Fatalf("monthly_change=%v; want 2.50", view.MonthlyChange)
	}
	backdated, err := s.CreateTransaction(ctx, u.ID, NewTransaction{OccurredAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), AmountSatang: money.Satang(100), Direction: "expense", AccountID: &accountID})
	if err != nil {
		t.Fatal(err)
	}
	view, err = s.Overview(ctx, u.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if view.NetWorth != "14.00" || view.History[len(view.History)-1].NetWorth != "14.00" || view.MonthlyChange == nil || *view.MonthlyChange != "1.50" {
		t.Fatalf("backdated mutation history=%+v change=%v", view.History, view.MonthlyChange)
	}
	if err = s.DeleteTransaction(ctx, u.ID, backdated.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteAccount(ctx, u.ID, accountID); err != nil {
		t.Fatal(err)
	}
	view, err = s.Overview(ctx, u.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if view.NetWorth != "0.00" || view.History[len(view.History)-1].NetWorth != "0.00" {
		t.Fatalf("deletion should persist in recorded history: %+v", view)
	}
	var eventCount int
	if err = s.DB().QueryRowContext(ctx, `SELECT count(*) FROM financial_events WHERE user_id=$1`, u.ID).Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if eventCount != 6 {
		t.Fatalf("recorded event count=%d; want 6", eventCount)
	}
}

func firstAccountID(t *testing.T, s *Store, userID uuid.UUID) uuid.UUID {
	t.Helper()
	list, err := s.ListAccounts(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("expected account")
	}
	return list[0].ID
}
