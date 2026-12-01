package store

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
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

func TestUpgradeFromLegacySchemaPreservesData(t *testing.T) {
	baseURL := os.Getenv("TEST_DATABASE_URL")
	if baseURL == "" {
		t.Skip("ข้ามเทสต์ migration: ยังไม่ได้ตั้ง TEST_DATABASE_URL")
	}
	admin, err := sql.Open("pgx", baseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := "upgrade_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.ExecContext(context.Background(), `CREATE SCHEMA `+schema); err != nil {
		t.Fatalf("สร้าง schema แยกไม่สำเร็จ: %v", err)
	}
	defer admin.ExecContext(context.Background(), `DROP SCHEMA `+schema+` CASCADE`)
	parsed, err := url.Parse(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	db, err := sql.Open("pgx", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if _, err = db.ExecContext(ctx, `CREATE TABLE schema_migrations(name text PRIMARY KEY,applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"0001_users.sql", "0002_categories.sql", "0003_transactions.sql"} {
		body, e := migrationFiles.ReadFile("migrations/" + name)
		if e != nil {
			t.Fatal(e)
		}
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = tx.ExecContext(ctx, string(body)); e != nil {
			tx.Rollback()
			t.Fatalf("apply %s: %v", name, e)
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO schema_migrations(name) VALUES($1)`, name); e != nil {
			tx.Rollback()
			t.Fatal(e)
		}
		if e = tx.Commit(); e != nil {
			t.Fatal(e)
		}
	}
	var userID, categoryID, transactionID uuid.UUID
	if err = db.QueryRowContext(ctx, `INSERT INTO users(line_user_id,display_name) VALUES('U-legacy','Legacy') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, `INSERT INTO categories(user_id,name,kind) VALUES($1,'legacy expense','expense') RETURNING id`, userID).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, `INSERT INTO transactions(user_id,occurred_at,amount_satang,direction,category_id,counterparty_name,note,source) VALUES($1,$2,12345,'expense',$3,'legacy shop','keep me','document') RETURNING id`, userID, time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC), categoryID).Scan(&transactionID); err != nil {
		t.Fatal(err)
	}
	if err = migrate(ctx, db); err != nil {
		t.Fatalf("upgrade migrations: %v", err)
	}
	var gotAmount int64
	var gotNote, gotSource string
	var gotDirection string
	var gotCategory uuid.UUID
	if err = db.QueryRowContext(ctx, `SELECT amount_satang,direction,category_id,note,source FROM transactions WHERE id=$1`, transactionID).Scan(&gotAmount, &gotDirection, &gotCategory, &gotNote, &gotSource); err != nil {
		t.Fatal(err)
	}
	if gotAmount != 12345 || gotDirection != "expense" || gotCategory != categoryID || gotNote != "keep me" || gotSource != "document" {
		t.Fatalf("legacy row changed: amount=%d direction=%s category=%s note=%s source=%s", gotAmount, gotDirection, gotCategory, gotNote, gotSource)
	}
	var added int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema=$1 AND table_name IN ('accounts','financial_events','user_settings','category_rules','pockets')`, schema).Scan(&added); err != nil {
		t.Fatal(err)
	}
	if added != 5 {
		t.Fatalf("added tables=%d; want 5", added)
	}
	var migrationCount int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&migrationCount); err != nil {
		t.Fatal(err)
	}
	if migrationCount != 5 {
		t.Fatalf("migration count=%d; want 5", migrationCount)
	}
	if err = migrate(ctx, db); err != nil {
		t.Fatalf("rerun migration: %v", err)
	}
}

func TestMigrateCreatesTables(t *testing.T) {
	s := newTestStore(t)

	tables := []string{"users", "categories", "transactions", "accounts", "financial_events", "user_settings", "category_rules", "pockets", "schema_migrations"}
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
	if count != 5 {
		t.Errorf("schema_migrations มี %d แถว ต้องการ 5", count)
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
