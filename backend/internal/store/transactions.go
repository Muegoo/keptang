package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/google/uuid"
)

// ErrNotFound ใช้ทั้งกรณีไม่มีรายการนั้นจริง ๆ และกรณีรายการนั้นเป็นของคนอื่น
// จงใจไม่แยกสองกรณีออกจากกัน เพราะการบอกว่า "มีอยู่แต่ไม่ใช่ของคุณ"
// คือการยืนยันให้ผู้โจมตีรู้ว่า id นั้นมีอยู่จริง
var ErrNotFound = errors.New("store: ไม่พบรายการ")

// ErrCategoryNotFound คือ sentinel แยกจาก ErrNotFound โดยตั้งใจ — UpdateTransaction ต้องแยก
// "ไม่พบรายการที่จะแก้" (404, URL ผิด) ออกจาก "category_id ที่ส่งมาไม่ใช่ของผู้ใช้" (400, body ผิด)
// ถ้าใช้ ErrNotFound ตัวเดียวกันทั้งคู่ handler ชั้น httpapi จะแยกสอง error นี้ไม่ได้เลย
var ErrCategoryNotFound = errors.New("store: ไม่มีหมวดหมู่นี้")

// ErrCategoryKindMismatch เกิดเมื่อเอาหมวดหมู่ kind=income ไปแปะรายการ direction=expense
// (หรือกลับกัน) ฐานข้อมูลบังคับกฎนี้เองไม่ได้เพราะ kind อยู่คนละตารางกับ direction
// ฝั่ง UI กรองตัวเลือกให้ตรงอยู่แล้ว แต่การกรองใน UI ไม่ใช่การบังคับใช้กฎ —
// เส้นทาง bulk ส่ง id หลายรายการที่ direction ต่างกันได้ จึงต้องกันที่ชั้นนี้
var ErrCategoryKindMismatch = errors.New("store: ประเภทหมวดหมู่ไม่ตรงกับประเภทของรายการ")

type Transaction struct {
	ID               uuid.UUID
	OccurredAt       time.Time
	AmountSatang     money.Satang
	Direction        string
	CategoryID       *uuid.UUID
	CounterpartyName string
	Note             string
	Source           string
}

type NewTransaction struct {
	OccurredAt       time.Time
	AmountSatang     money.Satang
	Direction        string
	CategoryID       *uuid.UUID
	CounterpartyName string
	Note             string
}

// TransactionFilter ค่าที่เป็นศูนย์แปลว่าไม่กรองด้วยเงื่อนไขนั้น
type TransactionFilter struct {
	From  time.Time
	To    time.Time
	Limit int
}

const defaultTransactionLimit = 200

// nullableUUID แปลง pointer เป็นค่าที่ driver เข้าใจ
// ส่ง *uuid.UUID ที่เป็น nil ตรง ๆ ไม่ได้ เพราะ driver จะเจอ typed nil pointer
// แล้วไม่รู้ว่าต้องเขียน NULL ลงไป
func nullableUUID(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return *id
}

// categoryKindOwnedBy คืน kind ของหมวดหมู่ที่เป็นของ userID เท่านั้น
// คืน ErrCategoryNotFound ทั้งกรณีไม่มีจริงและกรณีเป็นของคนอื่น เพื่อไม่บอกผู้โจมตี
// ว่า id นั้นมีอยู่จริงแค่ไม่ใช่ของเขา
func (s *Store) categoryKindOwnedBy(ctx context.Context, userID, categoryID uuid.UUID) (string, error) {
	var kind string
	err := s.db.QueryRowContext(ctx,
		"SELECT kind FROM categories WHERE id = $1 AND user_id = $2",
		categoryID, userID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrCategoryNotFound
	}
	if err != nil {
		return "", fmt.Errorf("store: ตรวจสอบหมวดหมู่ไม่สำเร็จ: %w", err)
	}
	return kind, nil
}

// verifyCategoryForDirection ยืนยันว่า categoryID (ถ้ามี) เป็นของ userID และ kind ตรงกับ
// direction ของรายการ ใช้ทั้งตอนสร้างและแก้รายการทีละรายการ
func (s *Store) verifyCategoryForDirection(
	ctx context.Context, userID uuid.UUID, categoryID *uuid.UUID, direction string,
) error {
	if categoryID == nil {
		return nil
	}
	kind, err := s.categoryKindOwnedBy(ctx, userID, *categoryID)
	if err != nil {
		return err
	}
	if kind != direction {
		return ErrCategoryKindMismatch
	}
	return nil
}

func (s *Store) CreateTransaction(ctx context.Context, userID uuid.UUID, in NewTransaction) (Transaction, error) {
	if err := s.verifyCategoryForDirection(ctx, userID, in.CategoryID, in.Direction); err != nil {
		return Transaction{}, err
	}

	tx := Transaction{
		OccurredAt:       in.OccurredAt,
		AmountSatang:     in.AmountSatang,
		Direction:        in.Direction,
		CategoryID:       in.CategoryID,
		CounterpartyName: in.CounterpartyName,
		Note:             in.Note,
		Source:           "manual",
	}

	err := s.db.QueryRowContext(ctx, `
		INSERT INTO transactions
			(user_id, occurred_at, amount_satang, direction, category_id, counterparty_name, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		userID, in.OccurredAt, int64(in.AmountSatang), in.Direction,
		nullableUUID(in.CategoryID), in.CounterpartyName, in.Note,
	).Scan(&tx.ID)
	if err != nil {
		return Transaction{}, fmt.Errorf("store: สร้างรายการไม่สำเร็จ: %w", err)
	}
	return tx, nil
}

// GetTransaction ดึงรายการเดียวที่เป็นของ userID เท่านั้น
//
// มีไว้เพราะหน้าแก้ไขต้องหารายการจาก id ตรง ๆ ไม่ใช่ไปค้นในผลของ ListTransactions
// ที่ถูกจำกัดจำนวนแถวไว้ — ถ้าผู้ใช้กรองดูรายการเก่าแล้วกดแก้ รายการนั้นจะไม่อยู่ใน
// ชุดล่าสุดที่ list คืนมา แล้วหน้าแก้ไขจะบอกว่า "ไม่พบรายการนี้" ทั้งที่มันมีอยู่จริง
func (s *Store) GetTransaction(ctx context.Context, userID, id uuid.UUID) (Transaction, error) {
	var t Transaction
	var amount int64
	var categoryID uuid.NullUUID

	err := s.db.QueryRowContext(ctx, `
		SELECT id, occurred_at, amount_satang, direction, category_id,
		       counterparty_name, note, source
		FROM transactions
		WHERE user_id = $1 AND id = $2`, userID, id).
		Scan(&t.ID, &t.OccurredAt, &amount, &t.Direction,
			&categoryID, &t.CounterpartyName, &t.Note, &t.Source)
	if errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	if err != nil {
		return Transaction{}, fmt.Errorf("store: อ่านรายการไม่สำเร็จ: %w", err)
	}
	if categoryID.Valid {
		catID := categoryID.UUID
		t.CategoryID = &catID
	}
	t.AmountSatang = money.Satang(amount)
	return t, nil
}

func (s *Store) ListTransactions(ctx context.Context, userID uuid.UUID, f TransactionFilter) ([]Transaction, error) {
	limit := f.Limit
	if limit <= 0 || limit > 1000 {
		limit = defaultTransactionLimit
	}

	// ส่ง from/to เป็น NULL เมื่อไม่ได้กรอง เพื่อให้ query เดียวใช้ได้ทุกกรณี
	var from, to any
	if !f.From.IsZero() {
		from = f.From
	}
	if !f.To.IsZero() {
		to = f.To
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, occurred_at, amount_satang, direction, category_id,
		       counterparty_name, note, source
		FROM transactions
		WHERE user_id = $1
		  AND ($2::timestamptz IS NULL OR occurred_at >= $2)
		  AND ($3::timestamptz IS NULL OR occurred_at <= $3)
		ORDER BY occurred_at DESC, id DESC
		LIMIT $4`, userID, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("store: อ่านรายการไม่สำเร็จ: %w", err)
	}
	defer rows.Close()

	list := []Transaction{}
	for rows.Next() {
		var t Transaction
		var amount int64
		// category_id เป็น NULL ได้ จึงต้องรับผ่าน NullUUID
		// scan ลง **uuid.UUID ตรง ๆ ไม่ได้ database/sql ไม่รองรับ
		var categoryID uuid.NullUUID
		if err := rows.Scan(&t.ID, &t.OccurredAt, &amount, &t.Direction,
			&categoryID, &t.CounterpartyName, &t.Note, &t.Source); err != nil {
			return nil, fmt.Errorf("store: อ่านแถวรายการไม่สำเร็จ: %w", err)
		}
		if categoryID.Valid {
			id := categoryID.UUID
			t.CategoryID = &id
		}
		t.AmountSatang = money.Satang(amount)
		list = append(list, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: อ่านรายการไม่ครบ: %w", err)
	}
	return list, nil
}

// UpdateTransaction แก้รายการที่เป็นของ userID เท่านั้น
// ถ้า id นั้นไม่มี หรือมีแต่เป็นของคนอื่น จะได้ ErrNotFound เหมือนกัน
func (s *Store) UpdateTransaction(ctx context.Context, userID, id uuid.UUID, in NewTransaction) (Transaction, error) {
	if err := s.verifyCategoryForDirection(ctx, userID, in.CategoryID, in.Direction); err != nil {
		return Transaction{}, err
	}

	tx := Transaction{
		ID:               id,
		OccurredAt:       in.OccurredAt,
		AmountSatang:     in.AmountSatang,
		Direction:        in.Direction,
		CategoryID:       in.CategoryID,
		CounterpartyName: in.CounterpartyName,
		Note:             in.Note,
	}

	err := s.db.QueryRowContext(ctx, `
		UPDATE transactions SET
			occurred_at = $3,
			amount_satang = $4,
			direction = $5,
			category_id = $6,
			counterparty_name = $7,
			note = $8,
			updated_at = now()
		WHERE user_id = $1 AND id = $2
		RETURNING source`,
		userID, id, in.OccurredAt, int64(in.AmountSatang), in.Direction,
		nullableUUID(in.CategoryID), in.CounterpartyName, in.Note,
	).Scan(&tx.Source)
	if errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	if err != nil {
		return Transaction{}, fmt.Errorf("store: แก้รายการไม่สำเร็จ: %w", err)
	}
	return tx, nil
}

// BulkChange บอกว่าจะแก้ฟิลด์ไหนบ้าง
// ใช้ธง SetXxx แยกจากค่า เพื่อแยก "ไม่แก้ฟิลด์นี้" ออกจาก "แก้ให้เป็นค่าว่าง"
// ถ้าใช้แค่ pointer เป็น nil จะแยกสองความหมายนี้ไม่ออก
type BulkChange struct {
	SetCategory bool
	CategoryID  *uuid.UUID // ใช้เมื่อ SetCategory เป็น true, nil แปลว่าล้างหมวดหมู่
	SetNote     bool
	Note        string
}

// BulkUpdateTransactions แก้หลายรายการในคราวเดียวแบบทั้งหมดหรือไม่ทำเลย
//
// ถ้ามี id ไหนไม่ใช่ของ userID จำนวนแถวที่แก้ได้จะไม่ครบ
// เมื่อไม่ครบจะ rollback ทั้งชุดแล้วคืน ErrNotFound
// ป้องกันไม่ให้ยิง id สุ่ม ๆ มาแล้วแก้ของคนอื่นได้บางส่วน
func (s *Store) BulkUpdateTransactions(ctx context.Context, userID uuid.UUID, ids []uuid.UUID, change BulkChange) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	if !change.SetCategory && !change.SetNote {
		return 0, fmt.Errorf("store: ไม่ได้ระบุว่าจะแก้อะไร")
	}
	// id ซ้ำทำให้นับจำนวนแถวเพี้ยน จึงตัดออกก่อน
	unique := make([]string, 0, len(ids))
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id.String())
	}

	if change.SetCategory && change.CategoryID != nil {
		kind, err := s.categoryKindOwnedBy(ctx, userID, *change.CategoryID)
		if err != nil {
			return 0, err
		}
		// bulk เลือกได้ทั้งรายรับและรายจ่ายปนกัน หมวดหมู่เดียวจึงอาจไม่ตรงกับบางแถว
		// ต้องตรวจทุกแถวก่อน ไม่ใช่แค่ตรวจตัวหมวดหมู่เหมือนเส้นทางทีละรายการ
		var mismatched int
		err = s.db.QueryRowContext(ctx, `
			SELECT count(*) FROM transactions
			WHERE user_id = $1 AND id = ANY($2::uuid[]) AND direction <> $3`,
			userID, unique, kind).Scan(&mismatched)
		if err != nil {
			return 0, fmt.Errorf("store: ตรวจประเภทของรายการไม่สำเร็จ: %w", err)
		}
		if mismatched > 0 {
			return 0, ErrCategoryKindMismatch
		}
	}

	setClauses := []string{"updated_at = now()"}
	args := []any{userID, unique}
	nextArg := 3

	if change.SetCategory {
		setClauses = append(setClauses, fmt.Sprintf("category_id = $%d", nextArg))
		args = append(args, nullableUUID(change.CategoryID))
		nextArg++
	}
	if change.SetNote {
		setClauses = append(setClauses, fmt.Sprintf("note = $%d", nextArg))
		args = append(args, change.Note)
		nextArg++
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: เริ่ม transaction ไม่สำเร็จ: %w", err)
	}
	defer tx.Rollback()

	query := fmt.Sprintf(`
		UPDATE transactions SET %s
		WHERE user_id = $1 AND id = ANY($2::uuid[])`,
		strings.Join(setClauses, ", "))

	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("store: แก้หลายรายการไม่สำเร็จ: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store: นับแถวที่แก้ไม่สำเร็จ: %w", err)
	}
	if int(affected) != len(unique) {
		return 0, ErrNotFound
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: commit ไม่สำเร็จ: %w", err)
	}
	return int(affected), nil
}

func (s *Store) DeleteTransaction(ctx context.Context, userID, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx,
		"DELETE FROM transactions WHERE user_id = $1 AND id = $2", userID, id)
	if err != nil {
		return fmt.Errorf("store: ลบรายการไม่สำเร็จ: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("store: นับแถวที่ลบไม่สำเร็จ: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
