package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Muegoo/slipjot/backend/internal/money"
)

func TestCreateAndListTransactions(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-tx", "ผู้ใช้")

	created, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:       time.Date(2026, 8, 18, 9, 30, 0, 0, time.UTC),
		AmountSatang:     money.Satang(25050),
		Direction:        "expense",
		CounterpartyName: "ร้านก๋วยเตี๋ยว",
		Note:             "มื้อเที่ยง",
	})
	if err != nil {
		t.Fatalf("สร้างรายการไม่สำเร็จ: %v", err)
	}
	if created.AmountSatang != money.Satang(25050) {
		t.Errorf("AmountSatang = %d", created.AmountSatang)
	}
	if created.Source != "manual" {
		t.Errorf("Source = %q ต้องการ manual", created.Source)
	}

	list, err := s.ListTransactions(ctx, user.ID, TransactionFilter{})
	if err != nil {
		t.Fatalf("อ่านรายการไม่สำเร็จ: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("ได้ %d รายการ ต้องการ 1", len(list))
	}
	if list[0].CounterpartyName != "ร้านก๋วยเตี๋ยว" {
		t.Errorf("CounterpartyName = %q", list[0].CounterpartyName)
	}
}

func TestListTransactionsIsolatesUsers(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob", "Bob")

	_, err := s.CreateTransaction(ctx, alice.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(10000),
		Direction:    "expense",
		Note:         "รายจ่ายลับของ Alice",
	})
	if err != nil {
		t.Fatalf("สร้างรายการของ Alice ไม่สำเร็จ: %v", err)
	}

	bobList, err := s.ListTransactions(ctx, bob.ID, TransactionFilter{})
	if err != nil {
		t.Fatalf("อ่านรายการของ Bob ไม่สำเร็จ: %v", err)
	}
	if len(bobList) != 0 {
		t.Fatalf("Bob เห็น %d รายการของคนอื่น — ข้อมูลรั่วข้ามผู้ใช้", len(bobList))
	}
}

func TestListTransactionsSortsNewestFirst(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-sort", "ผู้ใช้")
	base := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)

	for i, day := range []int{1, 5, 3} {
		_, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
			OccurredAt:   base.AddDate(0, 0, day),
			AmountSatang: money.Satang(100 * (i + 1)),
			Direction:    "expense",
		})
		if err != nil {
			t.Fatalf("สร้างรายการที่ %d ไม่สำเร็จ: %v", i, err)
		}
	}

	list, err := s.ListTransactions(ctx, user.ID, TransactionFilter{})
	if err != nil {
		t.Fatalf("อ่านรายการไม่สำเร็จ: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("ได้ %d รายการ ต้องการ 3", len(list))
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].OccurredAt.Before(list[i].OccurredAt) {
			t.Errorf("รายการไม่ได้เรียงจากใหม่ไปเก่า: %v มาก่อน %v",
				list[i-1].OccurredAt, list[i].OccurredAt)
		}
	}
}

func TestListTransactionsFiltersByDateRange(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-range", "ผู้ใช้")
	base := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)

	for _, day := range []int{1, 10, 20} {
		_, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
			OccurredAt:   base.AddDate(0, 0, day),
			AmountSatang: money.Satang(500),
			Direction:    "expense",
		})
		if err != nil {
			t.Fatalf("สร้างรายการวันที่ %d ไม่สำเร็จ: %v", day, err)
		}
	}

	list, err := s.ListTransactions(ctx, user.ID, TransactionFilter{
		From: base.AddDate(0, 0, 5),
		To:   base.AddDate(0, 0, 15),
	})
	if err != nil {
		t.Fatalf("อ่านรายการแบบมีช่วงวันไม่สำเร็จ: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("ได้ %d รายการ ต้องการ 1 รายการที่อยู่ในช่วง", len(list))
	}
}

func TestCreateTransactionRejectsCategoryFromAnotherUser(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice-cat", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob-cat", "Bob")

	aliceCategory, err := s.CreateCategory(ctx, alice.ID, "ของ Alice", "expense")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ของ Alice ไม่สำเร็จ: %v", err)
	}

	_, err = s.CreateTransaction(ctx, bob.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(1000),
		Direction:    "expense",
		CategoryID:   &aliceCategory.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v ต้องการ ErrNotFound เมื่อ Bob ใช้หมวดหมู่ของ Alice", err)
	}
}
