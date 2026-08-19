package linerichmenu

import (
	"strings"
	"testing"
)

func TestBuildMenuSingleCoversWholeImage(t *testing.T) {
	menu, err := BuildMenu("single", "1234-abcd", Size{Width: 2500, Height: 1686})
	if err != nil {
		t.Fatalf("BuildMenu คืน error: %v", err)
	}

	if len(menu.Areas) != 1 {
		t.Fatalf("ได้ %d พื้นที่ ต้องการ 1", len(menu.Areas))
	}
	b := menu.Areas[0].Bounds
	if b.X != 0 || b.Y != 0 || b.Width != 2500 || b.Height != 1686 {
		t.Errorf("พื้นที่ต้องคลุมทั้งรูป ได้ %+v", b)
	}
	if menu.Areas[0].Action.URI != "https://liff.line.me/1234-abcd" {
		t.Errorf("URI = %q", menu.Areas[0].Action.URI)
	}
}

// สามปุ่มต้องแบ่งความกว้างครบพอดี ไม่เหลือช่องว่างและไม่ทับกัน
// 2500 หาร 3 ไม่ลงตัว — ปุ่มสุดท้ายต้องกินเศษที่เหลือ ไม่งั้นขอบขวาจะกดไม่ได้
func TestBuildMenuThreeSplitsWidthExactly(t *testing.T) {
	menu, err := BuildMenu("three", "1234-abcd", Size{Width: 2500, Height: 1686})
	if err != nil {
		t.Fatalf("BuildMenu คืน error: %v", err)
	}

	if len(menu.Areas) != 3 {
		t.Fatalf("ได้ %d พื้นที่ ต้องการ 3", len(menu.Areas))
	}

	for i, a := range menu.Areas {
		if a.Bounds.Height != 1686 || a.Bounds.Y != 0 {
			t.Errorf("พื้นที่ %d ต้องสูงเต็มรูป ได้ %+v", i, a.Bounds)
		}
	}

	// ต่อกันสนิท: ขอบซ้ายของอันถัดไปต้องเท่ากับขอบขวาของอันก่อนหน้าเป๊ะ ๆ
	for i := 1; i < len(menu.Areas); i++ {
		prev := menu.Areas[i-1].Bounds
		if menu.Areas[i].Bounds.X != prev.X+prev.Width {
			t.Errorf("พื้นที่ %d เริ่มที่ x=%d แต่อันก่อนหน้าจบที่ %d",
				i, menu.Areas[i].Bounds.X, prev.X+prev.Width)
		}
	}

	last := menu.Areas[2].Bounds
	if last.X+last.Width != 2500 {
		t.Errorf("ขอบขวาสุด = %d ต้องเท่ากับความกว้างรูป 2500", last.X+last.Width)
	}
}

// LIFF รองรับ deep link ต่อ path ท้าย URL — สามปุ่มต้องพาไปคนละหน้า
func TestBuildMenuThreeUsesDistinctLiffPaths(t *testing.T) {
	menu, _ := BuildMenu("three", "1234-abcd", Size{Width: 2500, Height: 1686})

	seen := map[string]bool{}
	for _, a := range menu.Areas {
		if !strings.HasPrefix(a.Action.URI, "https://liff.line.me/1234-abcd") {
			t.Errorf("URI ต้องขึ้นต้นด้วย LIFF URL ของเรา ได้ %q", a.Action.URI)
		}
		if seen[a.Action.URI] {
			t.Errorf("URI ซ้ำ: %q", a.Action.URI)
		}
		seen[a.Action.URI] = true
	}
}

func TestBuildMenuRejectsUnknownLayout(t *testing.T) {
	if _, err := BuildMenu("ห้าปุ่ม", "1234-abcd", Size{Width: 2500, Height: 1686}); err == nil {
		t.Error("ต้องปฏิเสธ layout ที่ไม่รู้จัก")
	}
}

func TestBuildMenuRejectsEmptyLiffID(t *testing.T) {
	if _, err := BuildMenu("single", "", Size{Width: 2500, Height: 1686}); err == nil {
		t.Error("ต้องปฏิเสธ LIFF ID ว่าง ไม่งั้นจะได้เมนูที่กดแล้วเปิดหน้าเปล่า")
	}
}
