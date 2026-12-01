package money

import "testing"

func TestParseBaht(t *testing.T) {
	cases := []struct {
		input string
		want  Satang
	}{
		{"0", 0},
		{"0.01", 1},
		{"250", 25000},
		{"250.5", 25050},
		{"250.50", 25050},
		{"1000000.99", 100000099},
		{"92233720368547758.07", 9223372036854775807}, // max valid boundary
	}
	for _, c := range cases {
		got, err := ParseBaht(c.input)
		if err != nil {
			t.Errorf("ParseBaht(%q) คืน error: %v", c.input, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseBaht(%q) = %d ต้องการ %d", c.input, got, c.want)
		}
	}
}

func TestParseBahtRejectsBadInput(t *testing.T) {
	bad := []string{
		"",                     // ว่าง
		"abc",                  // ไม่ใช่ตัวเลข
		"250.505",              // ทศนิยมเกินสองตำแหน่ง สตางค์ไม่มีเศษ
		"-1",                   // ติดลบ ใช้ direction บอกทิศทางแทน
		"1,250.50",             // มีลูกน้ำ ให้ฝั่งเรียกใช้ตัดออกก่อน
		"250.",                 // ไม่มีตัวเลขหลังจุด
		"1e5",                  // สัญกรณ์วิทยาศาสตร์
		"9223372036854775807",  // max int64 — overflow after multiply by 100
		"92233720368547758.08", // max valid baht + 1 satang — overflow
		"99999999999999999999", // too large for int64
		"+100",                 // ไม่อนุญาตเครื่องหมายบวก
		"100.+5",               // ไม่อนุญาตเครื่องหมายบวกในทศนิยม
		"100.-5",               // ไม่อนุญาตเครื่องหมายลบในทศนิยม
		" 100",                 // ไม่อนุญาตช่องว่าง
		".50",                  // ไม่มีเลขหลักบาท
	}
	for _, in := range bad {
		if got, err := ParseBaht(in); err == nil {
			t.Errorf("ParseBaht(%q) = %d ต้องคืน error แต่ไม่คืน", in, got)
		}
	}
}

func TestSatangString(t *testing.T) {
	cases := []struct {
		input Satang
		want  string
	}{
		{0, "0.00"},
		{1, "0.01"},
		{25000, "250.00"},
		{25050, "250.50"},
		{100000099, "1000000.99"},
		{-1, "-0.01"},
		{-25050, "-250.50"},
		{-9223372036854775808, "-92233720368547758.08"},
	}
	for _, c := range cases {
		if got := c.input.String(); got != c.want {
			t.Errorf("Satang(%d).String() = %q ต้องการ %q", c.input, got, c.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	// แปลงไปกลับต้องได้ค่าเดิมเสมอ นี่คือคุณสมบัติที่ float ให้ไม่ได้
	for _, s := range []string{"0.01", "250.50", "999999.99"} {
		parsed, err := ParseBaht(s)
		if err != nil {
			t.Fatalf("ParseBaht(%q) คืน error: %v", s, err)
		}
		if got := parsed.String(); got != s {
			t.Errorf("แปลงไปกลับ %q ได้ %q", s, got)
		}
	}
}
