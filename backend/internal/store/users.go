package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID
	LineUserID  string
	DisplayName string
	Timezone    string
}

// EnsureUser หา user จาก LINE user id ถ้ายังไม่มีก็สร้างให้
// คืนค่าที่สองเป็น true เมื่อเพิ่งสร้างใหม่
//
// ใช้ ON CONFLICT แทนการเช็คก่อนแล้วค่อย insert เพราะสอง request
// ที่มาพร้อมกันตอนล็อกอินครั้งแรกจะแย่งกันสร้างจนได้ error
//
// method นี้ไม่หว่านหมวดหมู่ตั้งต้นให้ — ใช้เพื่อเตรียม user สำหรับเทสต์ของ package นี้เอง
// โค้ดจริงที่รับ login จาก LIFF ให้ใช้ EnsureUserWithDefaults แทน เพราะมันครอบ transaction เดียว
func (s *Store) EnsureUser(ctx context.Context, lineUserID, displayName string) (User, bool, error) {
	return ensureUser(ctx, s.db, lineUserID, displayName)
}

func ensureUser(ctx context.Context, db dbConn, lineUserID, displayName string) (User, bool, error) {
	var u User
	var inserted bool

	err := db.QueryRowContext(ctx, `
		INSERT INTO users (line_user_id, display_name)
		VALUES ($1, $2)
		ON CONFLICT (line_user_id) DO UPDATE SET display_name = EXCLUDED.display_name
		RETURNING id, line_user_id, display_name, timezone, (xmax = 0)`,
		lineUserID, displayName,
	).Scan(&u.ID, &u.LineUserID, &u.DisplayName, &u.Timezone, &inserted)
	if err != nil {
		return User{}, false, fmt.Errorf("store: หาหรือสร้าง user ไม่สำเร็จ: %w", err)
	}
	return u, inserted, nil
}

// EnsureUserWithDefaults หา user จาก LINE user id ถ้ายังไม่มีก็สร้างพร้อมหมวดหมู่ตั้งต้นในธุรกรรมเดียว
//
// สำคัญ: การสร้าง user กับการหว่านหมวดหมู่ตั้งต้นต้องอยู่ใน transaction เดียวกันเสมอ
// ถ้าแยกกันแล้วหว่านหมวดหมู่พังกลางคัน user ที่ commit ไปแล้วจะค้างอยู่แบบหมวดหมู่ไม่ครบถาวร
// เพราะรอบถัดไป EnsureUser จะเจอ user เดิมและรายงานว่าไม่ใช่ของใหม่ จึงไม่มีใครลองหว่านซ้ำให้อีกเลย
// การรวมเป็น transaction เดียวทำให้พังแล้ว rollback ทั้งชุด รอบถัดไปจึงเริ่มสร้างใหม่ทั้งหมดได้สะอาด
//
// ผู้ใช้เดิมที่มีอยู่แล้วจะไม่ถูกหว่านซ้ำ (กันไม่ให้หมวดหมู่ที่ผู้ใช้ลบทิ้งไปแล้วถูกสร้างคืนมาเอง)
func (s *Store) EnsureUserWithDefaults(ctx context.Context, lineUserID, displayName string) (User, error) {
	// Read-only fast path: เลี่ยงการเปิด write transaction และชน row lock ของ users ในทุก GET request
	var existing User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, line_user_id, display_name, timezone FROM users WHERE line_user_id = $1`,
		lineUserID,
	).Scan(&existing.ID, &existing.LineUserID, &existing.DisplayName, &existing.Timezone)
	if err == nil && existing.DisplayName == displayName {
		return existing, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("store: ตรวจสอบ user ไม่สำเร็จ: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("store: เริ่ม transaction สำหรับสร้าง user ไม่สำเร็จ: %w", err)
	}
	defer tx.Rollback()

	u, created, err := ensureUser(ctx, tx, lineUserID, displayName)
	if err != nil {
		return User{}, err
	}

	if created {
		if err := seedDefaultCategories(ctx, tx, u.ID); err != nil {
			return User{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("store: commit สร้าง user พร้อมหมวดหมู่ตั้งต้นไม่สำเร็จ: %w", err)
	}
	return u, nil
}
