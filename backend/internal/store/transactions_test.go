package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
	"github.com/google/uuid"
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
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("err = %v ต้องการ ErrCategoryNotFound เมื่อ Bob ใช้หมวดหมู่ของ Alice", err)
	}
}

func TestUpdateTransaction(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-update", "ผู้ใช้")
	created, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC),
		AmountSatang: money.Satang(10000),
		Direction:    "expense",
		Note:         "ก่อนแก้",
	})
	if err != nil {
		t.Fatalf("สร้างรายการไม่สำเร็จ: %v", err)
	}

	updated, err := s.UpdateTransaction(ctx, user.ID, created.ID, NewTransaction{
		OccurredAt:   time.Date(2026, 8, 19, 0, 0, 0, 0, time.UTC),
		AmountSatang: money.Satang(25050),
		Direction:    "income",
		Note:         "หลังแก้",
	})
	if err != nil {
		t.Fatalf("แก้รายการไม่สำเร็จ: %v", err)
	}
	if updated.AmountSatang != money.Satang(25050) {
		t.Errorf("AmountSatang = %d ต้องการ 25050", updated.AmountSatang)
	}
	if updated.Note != "หลังแก้" {
		t.Errorf("Note = %q", updated.Note)
	}
}

// นี่คือเทสต์ความปลอดภัยที่สำคัญที่สุดของ task นี้
func TestUpdateTransactionCannotTouchOtherUsersRow(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob", "Bob")

	aliceTx, err := s.CreateTransaction(ctx, alice.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(10000),
		Direction:    "expense",
		Note:         "ของ Alice",
	})
	if err != nil {
		t.Fatalf("สร้างรายการของ Alice ไม่สำเร็จ: %v", err)
	}

	_, err = s.UpdateTransaction(ctx, bob.ID, aliceTx.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(1),
		Direction:    "expense",
		Note:         "Bob แอบแก้",
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Bob แก้รายการของ Alice ได้ หรือได้ error ผิดชนิด: %v", err)
	}

	list, _ := s.ListTransactions(ctx, alice.ID, TransactionFilter{})
	if len(list) != 1 || list[0].Note != "ของ Alice" {
		t.Error("รายการของ Alice ถูกแก้โดยคนอื่น")
	}
}

// เหมือน TestCreateTransactionRejectsCategoryFromAnotherUser แต่สำหรับ UpdateTransaction —
// ต้องกันแบบเดียวกัน ไม่งั้นผู้ใช้แอบผูกรายการที่มีอยู่แล้วเข้ากับหมวดหมู่ของคนอื่นทีหลังได้
func TestUpdateTransactionRejectsCategoryFromAnotherUser(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice-upd-cat", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob-upd-cat", "Bob")

	aliceCategory, err := s.CreateCategory(ctx, alice.ID, "ของ Alice 2", "expense")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ของ Alice ไม่สำเร็จ: %v", err)
	}
	bobTx, err := s.CreateTransaction(ctx, bob.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(500),
		Direction:    "expense",
	})
	if err != nil {
		t.Fatalf("สร้างรายการของ Bob ไม่สำเร็จ: %v", err)
	}

	_, err = s.UpdateTransaction(ctx, bob.ID, bobTx.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(500),
		Direction:    "expense",
		CategoryID:   &aliceCategory.ID,
	})
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("err = %v ต้องการ ErrCategoryNotFound เมื่อ Bob แก้รายการให้ใช้หมวดหมู่ของ Alice", err)
	}
}

func TestDeleteTransaction(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-delete", "ผู้ใช้")
	created, _ := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(500),
		Direction:    "expense",
	})

	if err := s.DeleteTransaction(ctx, user.ID, created.ID); err != nil {
		t.Fatalf("ลบรายการไม่สำเร็จ: %v", err)
	}

	list, _ := s.ListTransactions(ctx, user.ID, TransactionFilter{})
	if len(list) != 0 {
		t.Errorf("ยังเหลือ %d รายการหลังลบ", len(list))
	}

	// ลบซ้ำต้องบอกว่าไม่พบ ไม่ใช่เงียบ ๆ ผ่านไป
	if err := s.DeleteTransaction(ctx, user.ID, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("ลบซ้ำได้ error %v ต้องการ ErrNotFound", err)
	}
}

func TestDeleteTransactionCannotTouchOtherUsersRow(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob", "Bob")

	aliceTx, _ := s.CreateTransaction(ctx, alice.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(10000),
		Direction:    "expense",
	})

	if err := s.DeleteTransaction(ctx, bob.ID, aliceTx.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Bob ลบรายการของ Alice ได้ หรือได้ error ผิดชนิด: %v", err)
	}

	list, _ := s.ListTransactions(ctx, alice.ID, TransactionFilter{})
	if len(list) != 1 {
		t.Error("รายการของ Alice ถูกลบโดยคนอื่น")
	}
}

func TestBulkUpdateSetsCategoryOnMany(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-bulk", "ผู้ใช้")
	category, err := s.CreateCategory(ctx, user.ID, "อาหาร", "expense")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ไม่สำเร็จ: %v", err)
	}

	ids := []uuid.UUID{}
	for i := 0; i < 3; i++ {
		created, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
			OccurredAt:   time.Now().UTC(),
			AmountSatang: money.Satang(1000),
			Direction:    "expense",
		})
		if err != nil {
			t.Fatalf("สร้างรายการที่ %d ไม่สำเร็จ: %v", i, err)
		}
		ids = append(ids, created.ID)
	}

	count, err := s.BulkUpdateTransactions(ctx, user.ID, ids, BulkChange{
		SetCategory: true,
		CategoryID:  &category.ID,
	})
	if err != nil {
		t.Fatalf("แก้หลายรายการไม่สำเร็จ: %v", err)
	}
	if count != 3 {
		t.Errorf("แก้ไป %d รายการ ต้องการ 3", count)
	}

	list, _ := s.ListTransactions(ctx, user.ID, TransactionFilter{})
	for _, tx := range list {
		if tx.CategoryID == nil || *tx.CategoryID != category.ID {
			t.Errorf("รายการ %s ยังไม่ได้หมวดหมู่ใหม่", tx.ID)
		}
	}
}

// ถ้ามี id ของคนอื่นปนมาแม้แค่ตัวเดียว ต้องไม่แก้อะไรเลยสักรายการ
func TestBulkUpdateIsAllOrNothing(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob", "Bob")

	bobTx, _ := s.CreateTransaction(ctx, bob.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(1000),
		Direction:    "expense",
		Note:         "ของ Bob",
	})
	aliceTx, _ := s.CreateTransaction(ctx, alice.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(1000),
		Direction:    "expense",
		Note:         "ของ Alice",
	})

	_, err := s.BulkUpdateTransactions(ctx, alice.ID,
		[]uuid.UUID{aliceTx.ID, bobTx.ID},
		BulkChange{SetNote: true, Note: "โดนแก้"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ได้ error %v ต้องการ ErrNotFound เพราะมี id ของคนอื่นปนมา", err)
	}

	aliceList, _ := s.ListTransactions(ctx, alice.ID, TransactionFilter{})
	if aliceList[0].Note != "ของ Alice" {
		t.Error("รายการของ Alice ถูกแก้ทั้งที่ทั้งชุดต้องถูกยกเลิก")
	}
	bobList, _ := s.ListTransactions(ctx, bob.ID, TransactionFilter{})
	if bobList[0].Note != "ของ Bob" {
		t.Error("รายการของ Bob ถูกแก้โดย Alice")
	}
}

func TestBulkUpdateClearsCategoryWithNil(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-clear", "ผู้ใช้")
	category, _ := s.CreateCategory(ctx, user.ID, "อาหาร", "expense")
	created, _ := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(1000),
		Direction:    "expense",
		CategoryID:   &category.ID,
	})

	_, err := s.BulkUpdateTransactions(ctx, user.ID, []uuid.UUID{created.ID},
		BulkChange{SetCategory: true, CategoryID: nil})
	if err != nil {
		t.Fatalf("ล้างหมวดหมู่ไม่สำเร็จ: %v", err)
	}

	list, _ := s.ListTransactions(ctx, user.ID, TransactionFilter{})
	if list[0].CategoryID != nil {
		t.Error("หมวดหมู่ยังไม่ถูกล้าง")
	}
}

func TestBulkUpdateRejectsEmptyChange(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-nochange", "ผู้ใช้")
	created, _ := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(1000),
		Direction:    "expense",
	})

	if _, err := s.BulkUpdateTransactions(ctx, user.ID, []uuid.UUID{created.ID}, BulkChange{}); err == nil {
		t.Error("ต้องปฏิเสธเมื่อไม่ได้บอกว่าจะแก้อะไร")
	}
}

// เหมือน TestUpdateTransactionRejectsCategoryFromAnotherUser แต่ผ่าน BulkUpdateTransactions —
// แผนเดิมของ task นี้ไม่ได้เช็ค ownership ของ category_id เลย ถ้าไม่กันไว้ผู้ใช้จะยัดหมวดหมู่
// ของคนอื่นให้รายการของตัวเองทีเดียวหลายสิบรายการผ่านทางลัดนี้ได้
func TestBulkUpdateRejectsCategoryFromAnotherUser(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice-bulk-cat", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob-bulk-cat", "Bob")

	aliceCategory, err := s.CreateCategory(ctx, alice.ID, "ของ Alice 3", "expense")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ของ Alice ไม่สำเร็จ: %v", err)
	}
	bobTx, err := s.CreateTransaction(ctx, bob.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(500),
		Direction:    "expense",
	})
	if err != nil {
		t.Fatalf("สร้างรายการของ Bob ไม่สำเร็จ: %v", err)
	}

	_, err = s.BulkUpdateTransactions(ctx, bob.ID, []uuid.UUID{bobTx.ID},
		BulkChange{SetCategory: true, CategoryID: &aliceCategory.ID})
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("err = %v ต้องการ ErrCategoryNotFound เมื่อ Bob ยัดหมวดหมู่ของ Alice ผ่าน bulk update", err)
	}

	list, _ := s.ListTransactions(ctx, bob.ID, TransactionFilter{})
	if list[0].CategoryID != nil {
		t.Error("หมวดหมู่ของ Bob ถูกแก้ทั้งที่ต้องถูกปฏิเสธ")
	}
}

// kind ของหมวดหมู่ต้องตรงกับ direction ของรายการเสมอ — ฟอร์มเดี่ยวฝั่ง frontend กรองให้แล้ว
// แต่การกรองฝั่ง UI ไม่ใช่การบังคับใช้กฎ ต้องกันที่ store ซึ่งเป็นทางผ่านเดียวของทุกเส้นทาง
func TestCreateTransactionRejectsCategoryOfWrongKind(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-kind-create", "ผู้ใช้")
	incomeCat, err := s.CreateCategory(ctx, user.ID, "เงินเดือน", "income")
	if err != nil {
		t.Fatalf("สร้างหมวดหมู่ไม่สำเร็จ: %v", err)
	}

	_, err = s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
		CategoryID:   &incomeCat.ID,
	})
	if !errors.Is(err, ErrCategoryKindMismatch) {
		t.Errorf("err = %v ต้องการ ErrCategoryKindMismatch", err)
	}
}

func TestUpdateTransactionRejectsCategoryOfWrongKind(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-kind-update", "ผู้ใช้")
	incomeCat, _ := s.CreateCategory(ctx, user.ID, "เงินเดือน", "income")
	tx, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
	})
	if err != nil {
		t.Fatalf("สร้างรายการไม่สำเร็จ: %v", err)
	}

	_, err = s.UpdateTransaction(ctx, user.ID, tx.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
		CategoryID:   &incomeCat.ID,
	})
	if !errors.Is(err, ErrCategoryKindMismatch) {
		t.Errorf("err = %v ต้องการ ErrCategoryKindMismatch", err)
	}
}

// เส้นทางที่เลี่ยงการกรองฝั่ง UI ได้ง่ายที่สุด เพราะ bulk bar ไม่รู้ direction ของแต่ละแถว
func TestBulkUpdateRejectsCategoryOfWrongKind(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-kind-bulk", "ผู้ใช้")
	incomeCat, _ := s.CreateCategory(ctx, user.ID, "เงินเดือน", "income")
	expenseTx, _ := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
	})

	_, err := s.BulkUpdateTransactions(ctx, user.ID, []uuid.UUID{expenseTx.ID},
		BulkChange{SetCategory: true, CategoryID: &incomeCat.ID})
	if !errors.Is(err, ErrCategoryKindMismatch) {
		t.Errorf("err = %v ต้องการ ErrCategoryKindMismatch", err)
	}

	list, _ := s.ListTransactions(ctx, user.ID, TransactionFilter{})
	if list[0].CategoryID != nil {
		t.Error("รายการถูกแปะหมวดหมู่ผิดประเภททั้งที่ต้องถูกปฏิเสธ")
	}
}

// ต้องไม่ไปบล็อกกรณีที่ถูกต้อง — kind ตรงกับ direction ยังทำได้ตามปกติ
func TestBulkUpdateAllowsMatchingKind(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-kind-ok", "ผู้ใช้")
	expenseCat, _ := s.CreateCategory(ctx, user.ID, "อาหาร", "expense")
	tx, _ := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
	})

	count, err := s.BulkUpdateTransactions(ctx, user.ID, []uuid.UUID{tx.ID},
		BulkChange{SetCategory: true, CategoryID: &expenseCat.ID})
	if err != nil {
		t.Fatalf("แก้หลายรายการที่ kind ตรงกันต้องผ่าน แต่ได้ error: %v", err)
	}
	if count != 1 {
		t.Errorf("count = %d ต้องการ 1", count)
	}
}

// ล้างหมวดหมู่ (CategoryID เป็น nil) ต้องยังทำได้ ไม่ติดกฎ kind
func TestBulkUpdateStillClearsCategory(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-kind-clear", "ผู้ใช้")
	cat, _ := s.CreateCategory(ctx, user.ID, "อาหาร", "expense")
	tx, _ := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(100),
		Direction:    "expense",
		CategoryID:   &cat.ID,
	})

	if _, err := s.BulkUpdateTransactions(ctx, user.ID, []uuid.UUID{tx.ID},
		BulkChange{SetCategory: true, CategoryID: nil}); err != nil {
		t.Fatalf("ล้างหมวดหมู่ต้องผ่าน แต่ได้ error: %v", err)
	}
}

// หน้าแก้ไขต้องดึงรายการทีละรายการได้ ไม่ใช่ไปค้นจาก list ที่ถูกจำกัด 200 รายการล่าสุด
// (ถ้าผู้ใช้กรองดูรายการเก่าแล้วกดแก้ รายการนั้นจะไม่อยู่ใน 200 ล่าสุด แล้วหาไม่เจอ)
func TestGetTransaction(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-get-one", "ผู้ใช้")
	created, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:       time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
		AmountSatang:     money.Satang(12345),
		Direction:        "expense",
		CounterpartyName: "ร้านเก่า",
	})
	if err != nil {
		t.Fatalf("สร้างรายการไม่สำเร็จ: %v", err)
	}

	got, err := s.GetTransaction(ctx, user.ID, created.ID)
	if err != nil {
		t.Fatalf("ดึงรายการไม่สำเร็จ: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID = %s ต้องการ %s", got.ID, created.ID)
	}
	if got.AmountSatang != money.Satang(12345) {
		t.Errorf("AmountSatang = %d", got.AmountSatang)
	}
	if got.CounterpartyName != "ร้านเก่า" {
		t.Errorf("CounterpartyName = %q", got.CounterpartyName)
	}
}

func TestGetTransactionCannotReadOtherUsersRow(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice-get", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob-get", "Bob")

	aliceTx, _ := s.CreateTransaction(ctx, alice.ID, NewTransaction{
		OccurredAt:   time.Now().UTC(),
		AmountSatang: money.Satang(999),
		Direction:    "expense",
		Note:         "ความลับของ Alice",
	})

	if _, err := s.GetTransaction(ctx, bob.ID, aliceTx.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Bob อ่านรายการของ Alice ได้ หรือได้ error ผิดชนิด: %v", err)
	}
}

// พิสูจน์ปัญหาที่ทำให้ต้องมีเมธอดนี้: รายการที่เก่ากว่า 200 รายการล่าสุดต้องยังดึงได้
func TestGetTransactionFindsRowBeyondDefaultListLimit(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-beyond-limit", "ผู้ใช้")
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	oldest, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
		OccurredAt:   base,
		AmountSatang: money.Satang(100),
		Direction:    "expense",
		Note:         "รายการเก่าสุด",
	})
	if err != nil {
		t.Fatalf("สร้างรายการเก่าสุดไม่สำเร็จ: %v", err)
	}
	for i := 1; i <= defaultTransactionLimit; i++ {
		if _, err := s.CreateTransaction(ctx, user.ID, NewTransaction{
			OccurredAt:   base.AddDate(0, 0, i),
			AmountSatang: money.Satang(100),
			Direction:    "expense",
		}); err != nil {
			t.Fatalf("สร้างรายการที่ %d ไม่สำเร็จ: %v", i, err)
		}
	}

	// ยืนยันก่อนว่า list ปกติมองไม่เห็นรายการเก่าสุดจริง ๆ
	list, _ := s.ListTransactions(ctx, user.ID, TransactionFilter{})
	for _, tx := range list {
		if tx.ID == oldest.ID {
			t.Fatal("เทสต์ตั้งสมมติฐานผิด — รายการเก่าสุดยังอยู่ใน list")
		}
	}

	if _, err := s.GetTransaction(ctx, user.ID, oldest.ID); err != nil {
		t.Errorf("ดึงรายการที่อยู่นอก 200 ล่าสุดไม่ได้: %v", err)
	}
}
