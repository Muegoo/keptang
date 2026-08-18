// Package store คุยกับ PostgreSQL
// เป็น package เดียวที่มี SQL อยู่ข้างใน — ที่อื่นห้ามเขียน SQL
package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"sort"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type Store struct {
	db *sql.DB
}

// dbConn คือความสามารถร่วมของ *sql.DB และ *sql.Tx ที่ query ในไฟล์อื่น ๆ ของ package นี้ต้องใช้
// ทำให้เขียน query ครั้งเดียวแล้วเรียกได้ทั้งนอก transaction (ผ่าน s.db) และในนั้น (ผ่าน tx)
// จุดประสงค์หลักคือให้ EnsureUserWithDefaults รวมสอง query เข้า transaction เดียวกันได้
type dbConn interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Open เชื่อมต่อฐานข้อมูลแล้วรัน migration ที่ยังไม่ได้รันให้ครบ
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("store: เปิดการเชื่อมต่อไม่สำเร็จ: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: ติดต่อฐานข้อมูลไม่ได้: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Close() error { return s.db.Close() }

// migrate รันไฟล์ .sql ใน migrations/ ตามลำดับชื่อ
// ไฟล์ไหนรันไปแล้วถูกบันทึกใน schema_migrations จึงข้ามไป
// แต่ละไฟล์รันใน transaction ของตัวเอง ถ้าพังกลางคันจะไม่ทิ้ง schema ค้างครึ่ง ๆ
func migrate(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name       text PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return fmt.Errorf("store: สร้างตาราง schema_migrations ไม่สำเร็จ: %w", err)
	}

	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("store: อ่านโฟลเดอร์ migrations ไม่สำเร็จ: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		var alreadyApplied bool
		err := db.QueryRowContext(ctx,
			"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)", name).
			Scan(&alreadyApplied)
		if err != nil {
			return fmt.Errorf("store: ตรวจสถานะ migration %s ไม่สำเร็จ: %w", name, err)
		}
		if alreadyApplied {
			continue
		}

		body, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("store: อ่านไฟล์ %s ไม่สำเร็จ: %w", name, err)
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("store: เริ่ม transaction สำหรับ %s ไม่สำเร็จ: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("store: รัน migration %s ไม่สำเร็จ: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO schema_migrations (name) VALUES ($1)", name); err != nil {
			tx.Rollback()
			return fmt.Errorf("store: บันทึก migration %s ไม่สำเร็จ: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("store: commit migration %s ไม่สำเร็จ: %w", name, err)
		}
	}
	return nil
}

// OpenForTest เปิดฐานข้อมูลแล้วล้างข้อมูลเดิมทิ้ง ใช้ในเทสต์เท่านั้น
//
// อยู่ที่นี่แทนที่จะเป็นไฟล์ _test.go เพราะ package อื่นก็ต้องใช้
// แต่จงใจไม่ import "testing" เข้ามาในไฟล์ที่คอมไพล์ไปกับไบนารีจริง
// แต่ละ package เขียนตัวห่อสั้น ๆ ของตัวเองที่เรียก t.Skip กับ t.Fatalf เอง
func OpenForTest(ctx context.Context, databaseURL string) (*Store, error) {
	s, err := Open(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	// ลบ users แล้ว categories กับ transactions หายตามด้วย ON DELETE CASCADE
	if _, err := s.db.ExecContext(ctx, "DELETE FROM users"); err != nil {
		s.Close()
		return nil, fmt.Errorf("store: ล้างข้อมูลเก่าไม่สำเร็จ: %w", err)
	}
	return s, nil
}
