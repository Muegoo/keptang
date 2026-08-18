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
