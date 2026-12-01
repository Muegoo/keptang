package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const MaxSafeSatang int64 = 9007199254740991

var (
	ErrConflict          = errors.New("store: conflict")
	ErrInsufficientFunds = errors.New("store: ยอดเงินไม่เพียงพอ")
	ErrOverflow          = errors.New("store: ยอดรวมเกินขอบเขต")
	ErrAccountReferenced = errors.New("store: บัญชียังถูกใช้งาน")
	ErrInvalidAccount    = errors.New("store: บัญชีไม่ถูกต้อง")
	ErrDuplicateRule     = errors.New("store: มีกฎนี้อยู่แล้ว")
	ErrInvalidRule       = errors.New("store: กฎไม่ถูกต้อง")
)

type Account struct {
	ID      uuid.UUID
	Name    string
	Kind    string
	Balance money.Satang
}

type Settings struct {
	HideBalances  bool
	ShowDecimals  bool
	Goal          money.Satang
	MonthlyBudget money.Satang
}

type CategoryRule struct {
	ID               uuid.UUID
	CounterpartyName string
	Direction        string
	CategoryID       uuid.UUID
}

type Overview struct {
	Assets        string
	Liabilities   string
	NetWorth      string
	MonthlyChange *string
	Income        string
	Expense       string
	Goal          string
	HideBalances  bool
	ShowDecimals  bool
	History       []HistoryPoint
}

type HistoryPoint struct {
	Month    string
	NetWorth string
}

type TransactionDraft struct {
	Transaction      NewTransaction
	RememberCategory bool
}

func lockUser(ctx context.Context, tx *sql.Tx, userID uuid.UUID) error {
	var id uuid.UUID
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("store: ล็อก user ไม่สำเร็จ: %w", err)
	}
	return nil
}

func beginFinancialWrite(ctx context.Context, db *sql.DB, userID uuid.UUID) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store: เริ่ม transaction ไม่สำเร็จ: %w", err)
	}
	if err := lockUser(ctx, tx, userID); err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}

func normalizedCounterparty(value string) (string, string, error) {
	display := norm.NFC.String(strings.Join(strings.Fields(norm.NFC.String(value)), " "))
	if display == "" || len([]rune(display)) > 80 {
		return "", "", ErrInvalidRule
	}
	return display, cases.Fold().String(display), nil
}

func accountKindValid(kind string) bool {
	switch kind {
	case "cash", "bank", "stocks", "funds", "gold", "other", "debt":
		return true
	}
	return false
}

func accountTotals(ctx context.Context, tx *sql.Tx, userID uuid.UUID) (assets, debts int64, err error) {
	var assetText, debtText string
	err = tx.QueryRowContext(ctx, `SELECT
		COALESCE(sum(balance_satang) FILTER (WHERE kind <> 'debt'), 0)::text,
		COALESCE(sum(balance_satang) FILTER (WHERE kind = 'debt'), 0)::text
		FROM accounts WHERE user_id = $1`, userID).Scan(&assetText, &debtText)
	if err != nil {
		return 0, 0, fmt.Errorf("store: รวมบัญชีไม่สำเร็จ: %w", err)
	}
	assets, err = strconv.ParseInt(assetText, 10, 64)
	if err != nil {
		return 0, 0, ErrOverflow
	}
	debts, err = strconv.ParseInt(debtText, 10, 64)
	if err != nil {
		return 0, 0, ErrOverflow
	}
	if assets > MaxSafeSatang || debts > MaxSafeSatang {
		return 0, 0, ErrOverflow
	}
	return assets, debts, nil
}

func recordNetWorthEvent(ctx context.Context, tx *sql.Tx, userID uuid.UUID, delta int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO financial_events(user_id, recorded_at, net_worth_delta) VALUES ($1, clock_timestamp(), $2)", userID, delta)
	if err != nil {
		return fmt.Errorf("store: บันทึกประวัติการเงินไม่สำเร็จ: %w", err)
	}
	return nil
}

func (s *Store) ListAccounts(ctx context.Context, userID uuid.UUID) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, kind, balance_satang FROM accounts WHERE user_id=$1 ORDER BY created_at,id`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: อ่านบัญชีไม่สำเร็จ: %w", err)
	}
	defer rows.Close()
	accounts := []Account{}
	for rows.Next() {
		var a Account
		var amount int64
		if err := rows.Scan(&a.ID, &a.Name, &a.Kind, &amount); err != nil {
			return nil, err
		}
		a.Balance = money.Satang(amount)
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (s *Store) CreateAccount(ctx context.Context, userID uuid.UUID, in Account) (Account, error) {
	if in.Name == "" || len([]rune(in.Name)) > 80 || !accountKindValid(in.Kind) || in.Balance < 0 || int64(in.Balance) > MaxSafeSatang {
		return Account{}, ErrInvalidAccount
	}
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return Account{}, err
	}
	defer tx.Rollback()
	assets, debt, err := accountTotals(ctx, tx, userID)
	if err != nil {
		return Account{}, err
	}
	if in.Kind == "debt" {
		if int64(in.Balance) > MaxSafeSatang-debt {
			return Account{}, ErrOverflow
		}
	} else if int64(in.Balance) > MaxSafeSatang-assets {
		return Account{}, ErrOverflow
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO accounts(user_id,name,kind,balance_satang) VALUES($1,$2,$3,$4) RETURNING id`, userID, in.Name, in.Kind, int64(in.Balance)).Scan(&in.ID)
	if err != nil {
		return Account{}, fmt.Errorf("store: สร้างบัญชีไม่สำเร็จ: %w", err)
	}
	delta := int64(in.Balance)
	if in.Kind == "debt" {
		delta = -delta
	}
	if err = recordNetWorthEvent(ctx, tx, userID, delta); err != nil {
		return Account{}, err
	}
	if err = tx.Commit(); err != nil {
		return Account{}, err
	}
	return in, nil
}

func (s *Store) UpdateAccount(ctx context.Context, userID, id uuid.UUID, in Account) (Account, error) {
	if in.Name == "" || len([]rune(in.Name)) > 80 || !accountKindValid(in.Kind) || in.Balance < 0 || int64(in.Balance) > MaxSafeSatang {
		return Account{}, ErrInvalidAccount
	}
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return Account{}, err
	}
	defer tx.Rollback()
	var old Account
	var oldBalance int64
	err = tx.QueryRowContext(ctx, `SELECT id,name,kind,balance_satang FROM accounts WHERE user_id=$1 AND id=$2 FOR UPDATE`, userID, id).Scan(&old.ID, &old.Name, &old.Kind, &oldBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, err
	}
	old.Balance = money.Satang(oldBalance)
	if in.Kind != "cash" && in.Kind != "bank" && (old.Kind == "cash" || old.Kind == "bank") {
		var refs int
		if e := tx.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE user_id=$1 AND (account_id=$2 OR to_account_id=$2)`, userID, id).Scan(&refs); e != nil {
			return Account{}, e
		}
		if refs > 0 {
			return Account{}, ErrConflict
		}
	}
	assets, debt, err := accountTotals(ctx, tx, userID)
	if err != nil {
		return Account{}, err
	}
	if old.Kind == "debt" {
		debt -= oldBalance
	} else {
		assets -= oldBalance
	}
	if in.Kind == "debt" {
		if int64(in.Balance) > MaxSafeSatang-debt {
			return Account{}, ErrOverflow
		}
	} else if int64(in.Balance) > MaxSafeSatang-assets {
		return Account{}, ErrOverflow
	}
	oldNW := oldBalance
	if old.Kind == "debt" {
		oldNW = -oldNW
	}
	newNW := int64(in.Balance)
	if in.Kind == "debt" {
		newNW = -newNW
	}
	_, err = tx.ExecContext(ctx, `UPDATE accounts SET name=$3,kind=$4,balance_satang=$5,updated_at=now() WHERE user_id=$1 AND id=$2`, userID, id, in.Name, in.Kind, int64(in.Balance))
	if err != nil {
		return Account{}, err
	}
	in.ID = id
	if err = recordNetWorthEvent(ctx, tx, userID, newNW-oldNW); err != nil {
		return Account{}, err
	}
	if err = tx.Commit(); err != nil {
		return Account{}, err
	}
	return in, nil
}

func (s *Store) DeleteAccount(ctx context.Context, userID, id uuid.UUID) error {
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var kind string
	var balance int64
	err = tx.QueryRowContext(ctx, `SELECT kind,balance_satang FROM accounts WHERE user_id=$1 AND id=$2 FOR UPDATE`, userID, id).Scan(&kind, &balance)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	var refs int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE user_id=$1 AND (account_id=$2 OR to_account_id=$2)`, userID, id).Scan(&refs); err != nil {
		return err
	}
	if refs > 0 {
		return ErrAccountReferenced
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM accounts WHERE user_id=$1 AND id=$2`, userID, id); err != nil {
		return err
	}
	delta := -balance
	if kind == "debt" {
		delta = balance
	}
	if err = recordNetWorthEvent(ctx, tx, userID, delta); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetSettings(ctx context.Context, userID uuid.UUID) (Settings, error) {
	var v Settings
	var goal, monthlyBudget int64
	err := s.db.QueryRowContext(ctx, `SELECT hide_balances,show_decimals,goal_satang,monthly_budget_satang FROM user_settings WHERE user_id=$1`, userID).Scan(&v.HideBalances, &v.ShowDecimals, &goal, &monthlyBudget)
	if errors.Is(err, sql.ErrNoRows) {
		return Settings{ShowDecimals: true}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	v.Goal = money.Satang(goal)
	v.MonthlyBudget = money.Satang(monthlyBudget)
	return v, nil
}

func (s *Store) PutSettings(ctx context.Context, userID uuid.UUID, v Settings) error {
	if v.Goal < 0 || int64(v.Goal) > MaxSafeSatang || v.MonthlyBudget < 0 || int64(v.MonthlyBudget) > MaxSafeSatang {
		return ErrInvalidAccount
	}
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO user_settings(user_id,hide_balances,show_decimals,goal_satang,monthly_budget_satang) VALUES($1,$2,$3,$4,$5) ON CONFLICT(user_id) DO UPDATE SET hide_balances=EXCLUDED.hide_balances,show_decimals=EXCLUDED.show_decimals,goal_satang=EXCLUDED.goal_satang,monthly_budget_satang=EXCLUDED.monthly_budget_satang,updated_at=now()`, userID, v.HideBalances, v.ShowDecimals, int64(v.Goal), int64(v.MonthlyBudget))
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ListCategoryRules(ctx context.Context, userID uuid.UUID) ([]CategoryRule, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,counterparty_name,direction,category_id FROM category_rules WHERE user_id=$1 ORDER BY counterparty_name,direction`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CategoryRule{}
	for rows.Next() {
		var r CategoryRule
		if err := rows.Scan(&r.ID, &r.CounterpartyName, &r.Direction, &r.CategoryID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) SaveCategoryRule(ctx context.Context, userID, id uuid.UUID, in CategoryRule) (CategoryRule, error) {
	display, key, err := normalizedCounterparty(in.CounterpartyName)
	if err != nil {
		return CategoryRule{}, err
	}
	if in.Direction != "income" && in.Direction != "expense" {
		return CategoryRule{}, ErrInvalidRule
	}
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return CategoryRule{}, err
	}
	defer tx.Rollback()
	if id != uuid.Nil {
		var owned uuid.UUID
		err = tx.QueryRowContext(ctx, `SELECT id FROM category_rules WHERE user_id=$1 AND id=$2 FOR UPDATE`, userID, id).Scan(&owned)
		if errors.Is(err, sql.ErrNoRows) {
			return CategoryRule{}, ErrNotFound
		}
		if err != nil {
			return CategoryRule{}, err
		}
	}
	var kind string
	err = tx.QueryRowContext(ctx, `SELECT kind FROM categories WHERE user_id=$1 AND id=$2`, userID, in.CategoryID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		return CategoryRule{}, ErrCategoryNotFound
	}
	if err != nil {
		return CategoryRule{}, err
	}
	if kind != in.Direction {
		return CategoryRule{}, ErrCategoryKindMismatch
	}
	if id == uuid.Nil {
		err = tx.QueryRowContext(ctx, `INSERT INTO category_rules(user_id,counterparty_key,counterparty_name,direction,category_id) VALUES($1,$2,$3,$4,$5) RETURNING id`, userID, key, display, in.Direction, in.CategoryID).Scan(&in.ID)
	} else {
		err = tx.QueryRowContext(ctx, `UPDATE category_rules SET counterparty_key=$3,counterparty_name=$4,direction=$5,category_id=$6,updated_at=now() WHERE user_id=$1 AND id=$2 RETURNING id`, userID, id, key, display, in.Direction, in.CategoryID).Scan(&in.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return CategoryRule{}, ErrNotFound
		}
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == postgresUniqueViolation {
			return CategoryRule{}, ErrDuplicateRule
		}
		return CategoryRule{}, err
	}
	in.CounterpartyName = display
	if err = tx.Commit(); err != nil {
		return CategoryRule{}, err
	}
	return in, nil
}

func (s *Store) DeleteCategoryRule(ctx context.Context, userID, id uuid.UUID) error {
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM category_rules WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *Store) Overview(ctx context.Context, userID uuid.UUID, months int) (Overview, error) {
	if months != 3 && months != 6 && months != 12 {
		months = 6
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return Overview{}, err
	}
	defer tx.Rollback()
	var timezone string
	if err = tx.QueryRowContext(ctx, `SELECT timezone FROM users WHERE id=$1`, userID).Scan(&timezone); err != nil {
		return Overview{}, err
	}
	loc, e := time.LoadLocation(timezone)
	if e != nil {
		return Overview{}, fmt.Errorf("store: timezone ของผู้ใช้ไม่ถูกต้อง: %w", e)
	}
	now := time.Now().In(loc)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	var assets, debt int64
	var hb, sd bool
	var as, ds string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(sum(balance_satang) FILTER(WHERE kind<>'debt'),0)::text,COALESCE(sum(balance_satang) FILTER(WHERE kind='debt'),0)::text FROM accounts WHERE user_id=$1`, userID).Scan(&as, &ds)
	if err != nil {
		return Overview{}, err
	}
	assets, err = strconv.ParseInt(as, 10, 64)
	if err != nil {
		return Overview{}, ErrOverflow
	}
	debt, err = strconv.ParseInt(ds, 10, 64)
	if err != nil {
		return Overview{}, ErrOverflow
	}
	var gs string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT goal_satang::text FROM user_settings WHERE user_id=$1),'0'),COALESCE((SELECT hide_balances FROM user_settings WHERE user_id=$1),false),COALESCE((SELECT show_decimals FROM user_settings WHERE user_id=$1),true)`, userID).Scan(&gs, &hb, &sd)
	if err != nil {
		return Overview{}, err
	}
	var income, expense string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(sum(amount_satang) FILTER(WHERE direction='income'),0)::text,COALESCE(sum(amount_satang) FILTER(WHERE direction='expense'),0)::text FROM transactions WHERE user_id=$1 AND direction IN ('income','expense') AND occurred_at >= $2 AND occurred_at < $3`, userID, monthStart, monthStart.AddDate(0, 1, 0)).Scan(&income, &expense)
	if err != nil {
		return Overview{}, err
	}
	var events int
	var net sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT count(*),sum(net_worth_delta)::text FROM financial_events WHERE user_id=$1 AND recorded_at < $2`, userID, monthStart).Scan(&events, &net)
	if err != nil {
		return Overview{}, err
	}
	change := (*string)(nil)
	if events > 0 {
		prev := int64(0)
		if net.Valid {
			prev, err = strconv.ParseInt(net.String, 10, 64)
			if err != nil {
				return Overview{}, fmt.Errorf("store: ยอดสิ้นเดือนก่อนผิดรูปแบบ: %w", err)
			}
		}
		changeValue, formatErr := formatSatangString(strconv.FormatInt(assets-debt-prev, 10))
		if formatErr != nil {
			return Overview{}, formatErr
		}
		change = strPtr(changeValue)
	}
	points := make([]HistoryPoint, 0, months)
	var has bool
	var carry int64
	start := monthStart.AddDate(0, -months+1, 0)
	var earliest sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT min(recorded_at) FROM financial_events WHERE user_id=$1`, userID).Scan(&earliest)
	if err != nil {
		return Overview{}, err
	}
	if earliest.Valid {
		first := time.Date(earliest.Time.In(loc).Year(), earliest.Time.In(loc).Month(), 1, 0, 0, 0, 0, loc)
		if first.After(start) {
			start = first
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT date_trunc('month',recorded_at AT TIME ZONE $2)::date::text,sum(net_worth_delta)::text FROM financial_events WHERE user_id=$1 AND recorded_at < $3 GROUP BY 1 ORDER BY 1`, userID, timezone, monthStart.AddDate(0, 1, 0))
	if err != nil {
		return Overview{}, err
	}
	deltas := map[string]int64{}
	for rows.Next() {
		var m, ds string
		if err = rows.Scan(&m, &ds); err != nil {
			rows.Close()
			return Overview{}, err
		}
		delta, parseErr := strconv.ParseInt(ds, 10, 64)
		if parseErr != nil {
			rows.Close()
			return Overview{}, fmt.Errorf("store: ประวัติมูลค่าสุทธิผิดรูปแบบ: %w", parseErr)
		}
		deltas[m[:7]] = delta
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return Overview{}, fmt.Errorf("store: อ่านประวัติไม่ครบ: %w", err)
	}
	rows.Close()
	var opening string
	var priorEvents int
	err = tx.QueryRowContext(ctx, `SELECT count(*),COALESCE(sum(net_worth_delta),0)::text FROM financial_events WHERE user_id=$1 AND recorded_at < $2`, userID, start).Scan(&priorEvents, &opening)
	if err != nil {
		return Overview{}, err
	}
	carry, err = strconv.ParseInt(opening, 10, 64)
	if err != nil {
		return Overview{}, fmt.Errorf("store: ยอดตั้งต้นของประวัติผิดรูปแบบ: %w", err)
	}
	if priorEvents > 0 {
		has = true
	}
	for m := start; m.Before(monthStart.AddDate(0, 1, 0)); m = m.AddDate(0, 1, 0) {
		if d, ok := deltas[m.Format("2006-01")]; ok {
			carry += d
			has = true
		}
		if has {
			formatted, formatErr := formatSatangString(strconv.FormatInt(carry, 10))
			if formatErr != nil {
				return Overview{}, formatErr
			}
			points = append(points, HistoryPoint{Month: m.Format("2006-01"), NetWorth: formatted})
		}
	}
	if len(points) > 0 {
		points[len(points)-1].NetWorth = money.Satang(assets - debt).String()
	}
	goal, err := strconv.ParseInt(gs, 10, 64)
	if err != nil {
		return Overview{}, err
	}
	incomeValue, err := formatSatangString(income)
	if err != nil {
		return Overview{}, err
	}
	expenseValue, err := formatSatangString(expense)
	if err != nil {
		return Overview{}, err
	}
	return Overview{Assets: money.Satang(assets).String(), Liabilities: money.Satang(debt).String(), NetWorth: money.Satang(assets - debt).String(), MonthlyChange: change, Income: incomeValue, Expense: expenseValue, Goal: money.Satang(goal).String(), HideBalances: hb, ShowDecimals: sd, History: points}, nil
}

func strPtr(s string) *string { return &s }

func formatSatangString(value string) (string, error) {
	amount, ok := new(big.Int).SetString(value, 10)
	if !ok {
		return "", fmt.Errorf("store: จำนวนสตางค์ผิดรูปแบบ")
	}
	negative := amount.Sign() < 0
	amount.Abs(amount)
	whole, fraction := new(big.Int), new(big.Int)
	whole.QuoRem(amount, big.NewInt(100), fraction)
	formatted := fmt.Sprintf("%s.%02d", whole.String(), fraction.Int64())
	if negative {
		return "-" + formatted, nil
	}
	return formatted, nil
}

func transactionDeltas(in NewTransaction, sign int64) map[uuid.UUID]int64 {
	out := map[uuid.UUID]int64{}
	amount := int64(in.AmountSatang) * sign
	switch in.Direction {
	case "income":
		if in.AccountID != nil {
			out[*in.AccountID] += amount
		}
	case "expense":
		if in.AccountID != nil {
			out[*in.AccountID] -= amount
		}
	case "transfer":
		if in.AccountID != nil {
			out[*in.AccountID] -= amount
		}
		if in.ToAccountID != nil {
			out[*in.ToAccountID] += amount
		}
	}
	return out
}

func validTransactionShape(in NewTransaction) error {
	if in.AmountSatang <= 0 || int64(in.AmountSatang) > MaxSafeSatang {
		return ErrInvalidAccount
	}
	switch in.Direction {
	case "income", "expense":
		if in.ToAccountID != nil {
			return ErrInvalidAccount
		}
	case "transfer":
		if in.CategoryID != nil || in.AccountID == nil || in.ToAccountID == nil || *in.AccountID == *in.ToAccountID {
			return ErrInvalidAccount
		}
	default:
		return ErrInvalidAccount
	}
	if in.Source != "" && in.Source != "manual" && in.Source != "document" {
		return ErrInvalidAccount
	}
	return nil
}

func validateTransactionReferences(ctx context.Context, tx *sql.Tx, userID uuid.UUID, in NewTransaction) error {
	if err := validTransactionShape(in); err != nil {
		return err
	}
	if in.RememberCategory {
		if in.Direction == "transfer" || in.CategoryID == nil {
			return ErrInvalidRule
		}
		if _, _, err := normalizedCounterparty(in.CounterpartyName); err != nil {
			return err
		}
	}
	if in.Direction != "transfer" {
		if err := verifyCategoryForDirectionConn(ctx, tx, userID, in.CategoryID, in.Direction); err != nil {
			return err
		}
	}
	for _, id := range []*uuid.UUID{in.AccountID, in.ToAccountID} {
		if id == nil {
			continue
		}
		var kind string
		err := tx.QueryRowContext(ctx, `SELECT kind FROM accounts WHERE user_id=$1 AND id=$2 FOR UPDATE`, userID, *id).Scan(&kind)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalidAccount
		}
		if err != nil {
			return err
		}
		if kind != "cash" && kind != "bank" {
			return ErrInvalidAccount
		}
	}
	return nil
}

func applyAccountDeltas(ctx context.Context, tx *sql.Tx, userID uuid.UUID, deltas map[uuid.UUID]int64) error {
	var netDelta int64
	for id, delta := range deltas {
		if delta == 0 {
			continue
		}
		var balance int64
		var kind string
		err := tx.QueryRowContext(ctx, `SELECT balance_satang,kind FROM accounts WHERE user_id=$1 AND id=$2 FOR UPDATE`, userID, id).Scan(&balance, &kind)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalidAccount
		}
		if err != nil {
			return err
		}
		if delta < 0 && balance < -delta {
			return ErrInsufficientFunds
		}
		if delta > 0 && balance > MaxSafeSatang-delta {
			return ErrOverflow
		}
		next := balance + delta
		if _, err = tx.ExecContext(ctx, `UPDATE accounts SET balance_satang=$3,updated_at=now() WHERE user_id=$1 AND id=$2`, userID, id, next); err != nil {
			return err
		}
		netDelta += delta
		if kind == "debt" {
			netDelta -= 2 * delta
		}
	}
	assets, debt, err := accountTotals(ctx, tx, userID)
	if err != nil {
		return err
	}
	_ = assets
	_ = debt
	if netDelta != 0 {
		return recordNetWorthEvent(ctx, tx, userID, netDelta)
	}
	return nil
}

func newTransactionRow(ctx context.Context, tx *sql.Tx, userID uuid.UUID, in NewTransaction) (Transaction, error) {
	if err := validateTransactionReferences(ctx, tx, userID, in); err != nil {
		return Transaction{}, err
	}
	source := in.Source
	if source == "" {
		source = "manual"
	}
	out := Transaction{OccurredAt: in.OccurredAt, AmountSatang: in.AmountSatang, Direction: in.Direction, CategoryID: in.CategoryID, CounterpartyName: in.CounterpartyName, Note: in.Note, Source: source, AccountID: in.AccountID, ToAccountID: in.ToAccountID}
	err := tx.QueryRowContext(ctx, `INSERT INTO transactions(user_id,occurred_at,amount_satang,direction,category_id,counterparty_name,note,source,account_id,to_account_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`, userID, in.OccurredAt, int64(in.AmountSatang), in.Direction, nullableUUID(in.CategoryID), in.CounterpartyName, in.Note, source, nullableUUID(in.AccountID), nullableUUID(in.ToAccountID)).Scan(&out.ID)
	if err != nil {
		return Transaction{}, err
	}
	return out, nil
}

func (s *Store) createTransaction(ctx context.Context, userID uuid.UUID, in NewTransaction) (Transaction, error) {
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return Transaction{}, err
	}
	defer tx.Rollback()
	out, err := newTransactionRow(ctx, tx, userID, in)
	if err != nil {
		return Transaction{}, err
	}
	if err = applyAccountDeltas(ctx, tx, userID, transactionDeltas(in, 1)); err != nil {
		return Transaction{}, err
	}
	if in.RememberCategory {
		if _, err = upsertCategoryRuleTx(ctx, tx, userID, in); err != nil {
			return Transaction{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Transaction{}, err
	}
	return out, nil
}

func readTransactionForUpdate(ctx context.Context, tx *sql.Tx, userID, id uuid.UUID) (Transaction, error) {
	var out Transaction
	var amount int64
	var cat, from, to uuid.NullUUID
	err := tx.QueryRowContext(ctx, `SELECT id,occurred_at,amount_satang,direction,category_id,counterparty_name,note,source,account_id,to_account_id FROM transactions WHERE user_id=$1 AND id=$2 FOR UPDATE`, userID, id).Scan(&out.ID, &out.OccurredAt, &amount, &out.Direction, &cat, &out.CounterpartyName, &out.Note, &out.Source, &from, &to)
	if errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	if err != nil {
		return Transaction{}, err
	}
	out.AmountSatang = money.Satang(amount)
	if cat.Valid {
		out.CategoryID = &cat.UUID
	}
	if from.Valid {
		out.AccountID = &from.UUID
	}
	if to.Valid {
		out.ToAccountID = &to.UUID
	}
	return out, nil
}

func (s *Store) updateTransaction(ctx context.Context, userID, id uuid.UUID, in NewTransaction) (Transaction, error) {
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return Transaction{}, err
	}
	defer tx.Rollback()
	old, err := readTransactionForUpdate(ctx, tx, userID, id)
	if err != nil {
		return Transaction{}, err
	}
	if in.Source == "" {
		in.Source = old.Source
	}
	if err = validateTransactionReferences(ctx, tx, userID, in); err != nil {
		return Transaction{}, err
	}
	deltas := transactionDeltas(old.NewTransaction(), -1)
	for key, value := range transactionDeltas(in, 1) {
		deltas[key] += value
	}
	out := Transaction{ID: id, OccurredAt: in.OccurredAt, AmountSatang: in.AmountSatang, Direction: in.Direction, CategoryID: in.CategoryID, CounterpartyName: in.CounterpartyName, Note: in.Note, Source: in.Source, AccountID: in.AccountID, ToAccountID: in.ToAccountID}
	if _, err = tx.ExecContext(ctx, `UPDATE transactions SET occurred_at=$3,amount_satang=$4,direction=$5,category_id=$6,counterparty_name=$7,note=$8,source=$9,account_id=$10,to_account_id=$11,updated_at=now() WHERE user_id=$1 AND id=$2`, userID, id, in.OccurredAt, int64(in.AmountSatang), in.Direction, nullableUUID(in.CategoryID), in.CounterpartyName, in.Note, in.Source, nullableUUID(in.AccountID), nullableUUID(in.ToAccountID)); err != nil {
		return Transaction{}, err
	}
	if err = applyAccountDeltas(ctx, tx, userID, deltas); err != nil {
		return Transaction{}, err
	}
	if in.RememberCategory {
		if _, err = upsertCategoryRuleTx(ctx, tx, userID, in); err != nil {
			return Transaction{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Transaction{}, err
	}
	return out, nil
}

func (t Transaction) NewTransaction() NewTransaction {
	return NewTransaction{OccurredAt: t.OccurredAt, AmountSatang: t.AmountSatang, Direction: t.Direction, CategoryID: t.CategoryID, CounterpartyName: t.CounterpartyName, Note: t.Note, AccountID: t.AccountID, ToAccountID: t.ToAccountID, Source: t.Source}
}

func (s *Store) deleteTransaction(ctx context.Context, userID, id uuid.UUID) error {
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	old, err := readTransactionForUpdate(ctx, tx, userID, id)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM transactions WHERE user_id=$1 AND id=$2`, userID, id); err != nil {
		return err
	}
	if err = applyAccountDeltas(ctx, tx, userID, transactionDeltas(old.NewTransaction(), -1)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CreateTransactionBatch(ctx context.Context, userID uuid.UUID, drafts []TransactionDraft) ([]Transaction, error) {
	if len(drafts) < 1 || len(drafts) > 30 {
		return nil, ErrInvalidAccount
	}
	tx, err := beginFinancialWrite(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	out := make([]Transaction, 0, len(drafts))
	for _, draft := range drafts {
		if draft.RememberCategory && (draft.Transaction.Direction == "transfer" || draft.Transaction.CategoryID == nil) {
			return nil, ErrInvalidRule
		}
		created, e := newTransactionRow(ctx, tx, userID, draft.Transaction)
		if e != nil {
			return nil, e
		}
		if e = applyAccountDeltas(ctx, tx, userID, transactionDeltas(draft.Transaction, 1)); e != nil {
			return nil, e
		}
		if draft.RememberCategory {
			if _, e = upsertCategoryRuleTx(ctx, tx, userID, draft.Transaction); e != nil {
				return nil, e
			}
		}
		out = append(out, created)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func upsertCategoryRuleTx(ctx context.Context, tx *sql.Tx, userID uuid.UUID, in NewTransaction) (CategoryRule, error) {
	display, key, err := normalizedCounterparty(in.CounterpartyName)
	if err != nil {
		return CategoryRule{}, err
	}
	if in.CategoryID == nil {
		return CategoryRule{}, ErrInvalidRule
	}
	kind, err := categoryKindOwnedByConn(ctx, tx, userID, *in.CategoryID)
	if err != nil {
		return CategoryRule{}, err
	}
	if kind != in.Direction {
		return CategoryRule{}, ErrCategoryKindMismatch
	}
	var out CategoryRule
	err = tx.QueryRowContext(ctx, `INSERT INTO category_rules(user_id,counterparty_key,counterparty_name,direction,category_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT(user_id,counterparty_key,direction) DO UPDATE SET counterparty_name=EXCLUDED.counterparty_name,category_id=EXCLUDED.category_id,updated_at=now() RETURNING id,counterparty_name,direction,category_id`, userID, key, display, in.Direction, *in.CategoryID).Scan(&out.ID, &out.CounterpartyName, &out.Direction, &out.CategoryID)
	return out, err
}
