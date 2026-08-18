package store

import (
	"context"
	"os"
	"testing"
)

// newTestStore เป็นตัวห่อของ OpenForTest สำหรับเทสต์ใน package นี้
// ข้ามเทสต์ไปเลยถ้ายังไม่ได้ตั้ง TEST_DATABASE_URL
func newTestStore(t *testing.T) *Store {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("ข้ามเทสต์ที่ต้องใช้ฐานข้อมูล: ยังไม่ได้ตั้ง TEST_DATABASE_URL")
	}

	s, err := OpenForTest(context.Background(), url)
	if err != nil {
		t.Fatalf("เปิดฐานข้อมูลสำหรับเทสต์ไม่สำเร็จ: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestMigrateCreatesTables(t *testing.T) {
	s := newTestStore(t)

	tables := []string{"users", "categories", "transactions", "schema_migrations"}
	for _, table := range tables {
		var exists bool
		err := s.DB().QueryRowContext(context.Background(),
			"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = $1)",
			table).Scan(&exists)
		if err != nil {
			t.Fatalf("ถามหาตาราง %s ไม่สำเร็จ: %v", table, err)
		}
		if !exists {
			t.Errorf("ไม่พบตาราง %s หลังรัน migration", table)
		}
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	s := newTestStore(t)

	// รันซ้ำต้องไม่พัง เพราะตอนเซิร์ฟเวอร์รีสตาร์ตมันจะรันทุกครั้ง
	if err := migrate(context.Background(), s.DB()); err != nil {
		t.Fatalf("รัน migration รอบสองไม่สำเร็จ: %v", err)
	}

	var count int
	err := s.DB().QueryRowContext(context.Background(),
		"SELECT count(*) FROM schema_migrations").Scan(&count)
	if err != nil {
		t.Fatalf("นับ schema_migrations ไม่สำเร็จ: %v", err)
	}
	if count != 3 {
		t.Errorf("schema_migrations มี %d แถว ต้องการ 3", count)
	}
}

func TestAmountMustBePositive(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	var userID string
	err := s.DB().QueryRowContext(ctx,
		"INSERT INTO users (line_user_id) VALUES ('U-test') RETURNING id").Scan(&userID)
	if err != nil {
		t.Fatalf("สร้าง user ไม่สำเร็จ: %v", err)
	}

	_, err = s.DB().ExecContext(ctx,
		`INSERT INTO transactions (user_id, occurred_at, amount_satang, direction)
		 VALUES ($1, now(), 0, 'expense')`, userID)
	if err == nil {
		t.Error("ฐานข้อมูลต้องปฏิเสธจำนวนเงิน 0 แต่รับเข้าไป")
	}
}
