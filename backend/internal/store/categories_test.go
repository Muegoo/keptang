package store

import (
	"context"
	"errors"
	"testing"
)

func TestSeedDefaultCategories(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, err := s.EnsureUser(ctx, "U-seed", "ผู้ใช้")
	if err != nil {
		t.Fatalf("สร้าง user ไม่สำเร็จ: %v", err)
	}

	if err := s.SeedDefaultCategories(ctx, user.ID); err != nil {
		t.Fatalf("หว่านหมวดหมู่ตั้งต้นไม่สำเร็จ: %v", err)
	}

	cats, err := s.ListCategories(ctx, user.ID)
	if err != nil {
		t.Fatalf("อ่านหมวดหมู่ไม่สำเร็จ: %v", err)
	}
	if len(cats) != len(defaultCategories) {
		t.Fatalf("ได้ %d หมวด ต้องการ %d", len(cats), len(defaultCategories))
	}

	// หว่านซ้ำต้องไม่พังและไม่เพิ่มของซ้ำ
	if err := s.SeedDefaultCategories(ctx, user.ID); err != nil {
		t.Fatalf("หว่านรอบสองไม่สำเร็จ: %v", err)
	}
	again, err := s.ListCategories(ctx, user.ID)
	if err != nil {
		t.Fatalf("อ่านหมวดหมู่รอบสองไม่สำเร็จ: %v", err)
	}
	if len(again) != len(cats) {
		t.Errorf("หว่านซ้ำแล้วได้ %d หมวด ต้องเท่าเดิมคือ %d", len(again), len(cats))
	}
}

func TestListCategoriesIsolatesUsers(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	alice, _, _ := s.EnsureUser(ctx, "U-alice", "Alice")
	bob, _, _ := s.EnsureUser(ctx, "U-bob", "Bob")

	if _, err := s.CreateCategory(ctx, alice.ID, "ของลับของ Alice", "expense"); err != nil {
		t.Fatalf("สร้างหมวดหมู่ของ Alice ไม่สำเร็จ: %v", err)
	}

	bobCats, err := s.ListCategories(ctx, bob.ID)
	if err != nil {
		t.Fatalf("อ่านหมวดหมู่ของ Bob ไม่สำเร็จ: %v", err)
	}
	for _, c := range bobCats {
		if c.Name == "ของลับของ Alice" {
			t.Fatal("Bob เห็นหมวดหมู่ของ Alice — ข้อมูลรั่วข้ามผู้ใช้")
		}
	}
	if len(bobCats) != 0 {
		t.Errorf("Bob ต้องยังไม่มีหมวดหมู่เลย แต่มี %d", len(bobCats))
	}
}

func TestCreateCategoryRejectsBadKind(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-kind", "ผู้ใช้")

	if _, err := s.CreateCategory(ctx, user.ID, "มั่ว", "ไม่ใช่ทั้งสองอย่าง"); err == nil {
		t.Error("ต้องปฏิเสธ kind ที่ไม่ใช่ income หรือ expense")
	}
}

func TestCreateCategoryRejectsDuplicate(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	user, _, _ := s.EnsureUser(ctx, "U-dup", "ผู้ใช้")

	if _, err := s.CreateCategory(ctx, user.ID, "อาหาร", "expense"); err != nil {
		t.Fatalf("สร้างหมวดหมู่แรกไม่สำเร็จ: %v", err)
	}
	_, err := s.CreateCategory(ctx, user.ID, "อาหาร", "expense")
	if err == nil {
		t.Fatal("ต้องปฏิเสธหมวดหมู่ชื่อซ้ำของผู้ใช้คนเดิม")
	}
	if !errors.Is(err, ErrDuplicateCategory) {
		t.Errorf("err = %v ต้องการ ErrDuplicateCategory", err)
	}
}
