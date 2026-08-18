package store

import (
	"context"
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
// คืนค่าที่สองเป็น true เมื่อเพิ่งสร้างใหม่ ผู้เรียกใช้ค่านี้ตัดสินใจหว่านหมวดหมู่ตั้งต้น
//
// ใช้ ON CONFLICT แทนการเช็คก่อนแล้วค่อย insert เพราะสอง request
// ที่มาพร้อมกันตอนล็อกอินครั้งแรกจะแย่งกันสร้างจนได้ error
func (s *Store) EnsureUser(ctx context.Context, lineUserID, displayName string) (User, bool, error) {
	var u User
	var inserted bool

	err := s.db.QueryRowContext(ctx, `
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
