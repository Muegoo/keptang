package store

import (
	"context"
	"testing"
)

func TestEnsureUserCreatesThenReuses(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	first, created, err := s.EnsureUser(ctx, "U-1234", "ธิติวุฒิ")
	if err != nil {
		t.Fatalf("EnsureUser ครั้งแรกล้มเหลว: %v", err)
	}
	if !created {
		t.Error("ครั้งแรกต้องรายงานว่าสร้างใหม่")
	}
	if first.LineUserID != "U-1234" {
		t.Errorf("LineUserID = %q", first.LineUserID)
	}
	if first.DisplayName != "ธิติวุฒิ" {
		t.Errorf("DisplayName = %q", first.DisplayName)
	}
	if first.Timezone != "Asia/Bangkok" {
		t.Errorf("Timezone = %q ต้องการค่าตั้งต้น Asia/Bangkok", first.Timezone)
	}

	second, created, err := s.EnsureUser(ctx, "U-1234", "ชื่อใหม่")
	if err != nil {
		t.Fatalf("EnsureUser ครั้งที่สองล้มเหลว: %v", err)
	}
	if created {
		t.Error("ครั้งที่สองต้องไม่รายงานว่าสร้างใหม่")
	}
	if second.ID != first.ID {
		t.Errorf("ได้ user คนละคน: %s กับ %s", first.ID, second.ID)
	}
	if second.DisplayName != "ชื่อใหม่" {
		t.Errorf("DisplayName = %q ต้องอัปเดตตามที่ LINE ส่งมาล่าสุด", second.DisplayName)
	}
}

func TestEnsureUserSeparatesDifferentLineIDs(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	a, _, err := s.EnsureUser(ctx, "U-aaa", "A")
	if err != nil {
		t.Fatalf("สร้าง user A ไม่สำเร็จ: %v", err)
	}
	b, _, err := s.EnsureUser(ctx, "U-bbb", "B")
	if err != nil {
		t.Fatalf("สร้าง user B ไม่สำเร็จ: %v", err)
	}
	if a.ID == b.ID {
		t.Error("LINE user id คนละตัวต้องได้ user คนละคน")
	}
}

func TestEnsureUserWithDefaultsCreatesUserAndSeeds(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, err := s.EnsureUserWithDefaults(ctx, "U-first-login", "ผู้ใช้ใหม่")
	if err != nil {
		t.Fatalf("EnsureUserWithDefaults ล้มเหลว: %v", err)
	}
	if user.LineUserID != "U-first-login" {
		t.Errorf("LineUserID = %q", user.LineUserID)
	}

	cats, err := s.ListCategories(ctx, user.ID)
	if err != nil {
		t.Fatalf("อ่านหมวดหมู่ไม่สำเร็จ: %v", err)
	}
	if len(cats) != len(defaultCategories) {
		t.Fatalf("ได้ %d หมวด ต้องการ %d", len(cats), len(defaultCategories))
	}
}

// ถ้า login ครั้งถัดไปหว่านหมวดหมู่ตั้งต้นซ้ำ หมวดที่ผู้ใช้ลบทิ้งไปเองจะถูกสร้างคืนมาโดยที่ไม่มีใครขอ
// เทสต์นี้พิสูจน์ว่า EnsureUserWithDefaults หว่านให้แค่ตอนสร้าง user ใหม่เท่านั้น
func TestEnsureUserWithDefaultsDoesNotReseedReturningUser(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, err := s.EnsureUserWithDefaults(ctx, "U-returning", "ผู้ใช้")
	if err != nil {
		t.Fatalf("login ครั้งแรกล้มเหลว: %v", err)
	}

	before, err := s.ListCategories(ctx, user.ID)
	if err != nil {
		t.Fatalf("อ่านหมวดหมู่ไม่สำเร็จ: %v", err)
	}
	if len(before) != len(defaultCategories) {
		t.Fatalf("ได้ %d หมวด ต้องการ %d", len(before), len(defaultCategories))
	}

	if _, err := s.DB().ExecContext(ctx, "DELETE FROM categories WHERE id = $1", before[0].ID); err != nil {
		t.Fatalf("ลบหมวดหมู่ทดสอบไม่สำเร็จ: %v", err)
	}

	if _, err := s.EnsureUserWithDefaults(ctx, "U-returning", "ผู้ใช้"); err != nil {
		t.Fatalf("login ครั้งที่สองล้มเหลว: %v", err)
	}

	after, err := s.ListCategories(ctx, user.ID)
	if err != nil {
		t.Fatalf("อ่านหมวดหมู่รอบสองไม่สำเร็จ: %v", err)
	}
	if len(after) != len(defaultCategories)-1 {
		t.Errorf("ได้ %d หมวดหลัง login ซ้ำ ต้องการ %d (ห้ามหว่านซ้ำจนคืนหมวดที่ผู้ใช้ลบไปแล้ว)",
			len(after), len(defaultCategories)-1)
	}
}

// จำลองการหว่านหมวดหมู่พังกลางคัน (แถวที่ 4 ละเมิด CHECK constraint ของ kind)
// ต้องพิสูจน์ว่า user ที่เพิ่ง insert ไปก็ถูก rollback ด้วย ไม่ใช่แค่หมวดหมู่
// ไม่งั้นบัญชีจะค้างถาวรแบบ "มี user แต่หมวดหมู่ไม่ครบ" เพราะรอบถัดไป EnsureUser จะเจอ user เดิม
// แล้วคิดว่าไม่ใช่ของใหม่ จึงไม่มีใครลองหว่านซ้ำให้อีกเลย
func TestEnsureUserWithDefaultsRollsBackUserOnSeedFailure(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	original := defaultCategories
	t.Cleanup(func() { defaultCategories = original })
	defaultCategories = []Category{
		{Name: "อาหารและเครื่องดื่ม", Kind: "expense"},
		{Name: "เดินทาง", Kind: "expense"},
		{Name: "ที่พักและสาธารณูปโภค", Kind: "expense"},
		{Name: "หมวดพัง", Kind: "ไม่ใช่ทั้งสองอย่าง"}, // ละเมิด CHECK (kind IN ('income','expense')) จงใจ
	}

	if _, err := s.EnsureUserWithDefaults(ctx, "U-rollback", "ผู้ใช้"); err == nil {
		t.Fatal("ต้องพังเมื่อหว่านหมวดหมู่ไม่สำเร็จ")
	}

	var userCount int
	err := s.DB().QueryRowContext(ctx,
		"SELECT count(*) FROM users WHERE line_user_id = $1", "U-rollback").Scan(&userCount)
	if err != nil {
		t.Fatalf("นับ user ไม่สำเร็จ: %v", err)
	}
	if userCount != 0 {
		t.Errorf("user ต้องถูก rollback ไปพร้อมหมวดหมู่ที่หว่านไม่ครบ แต่เจอ %d แถวค้างอยู่", userCount)
	}

	var catCount int
	if err := s.DB().QueryRowContext(ctx, "SELECT count(*) FROM categories").Scan(&catCount); err != nil {
		t.Fatalf("นับหมวดหมู่ไม่สำเร็จ: %v", err)
	}
	if catCount != 0 {
		t.Errorf("ต้องไม่มีหมวดหมู่ค้างจากความพยายามที่ล้มเหลว แต่เจอ %d แถว", catCount)
	}
}
