package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Muegoo/slipjot/backend/internal/money"
	"github.com/google/uuid"
)

// ErrNotFound ใช้ทั้งกรณีไม่มีรายการนั้นจริง ๆ และกรณีรายการนั้นเป็นของคนอื่น
// จงใจไม่แยกสองกรณีออกจากกัน เพราะการบอกว่า "มีอยู่แต่ไม่ใช่ของคุณ"
// คือการยืนยันให้ผู้โจมตีรู้ว่า id นั้นมีอยู่จริง
var ErrNotFound = errors.New("store: ไม่พบรายการ")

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

func (s *Store) CreateTransaction(ctx context.Context, userID uuid.UUID, in NewTransaction) (Transaction, error) {
	// category_id ต้องเป็นของ userID เท่านั้น ไม่งั้นผู้ใช้คนหนึ่งจะแปะรายการของตัวเอง
	// เข้ากับหมวดหมู่ของอีกคนได้ — ใช้ ErrNotFound เดียวกับกรณีไม่มีอยู่จริง
	// เพื่อไม่บอกผู้โจมตีว่า id นั้นมีอยู่จริงแค่ไม่ใช่ของเขา
	if in.CategoryID != nil {
		var owned bool
		err := s.db.QueryRowContext(ctx,
			"SELECT EXISTS (SELECT 1 FROM categories WHERE id = $1 AND user_id = $2)",
			*in.CategoryID, userID).Scan(&owned)
		if err != nil {
			return Transaction{}, fmt.Errorf("store: ตรวจสอบหมวดหมู่ไม่สำเร็จ: %w", err)
		}
		if !owned {
			return Transaction{}, ErrNotFound
		}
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
