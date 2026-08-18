// Package money จัดการจำนวนเงินเป็นจำนวนเต็มหน่วยสตางค์
//
// ทำไมไม่ใช้ float: เลขทศนิยมฐานสองแทน 0.1 หรือ 0.01 ได้ไม่ตรง
// พอบวกกันหลายพันรายการความคลาดเคลื่อนสะสมจนยอดรวมไม่ตรงกับที่ผู้ใช้เห็น
// จำนวนเต็มไม่มีปัญหานี้เลย
package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Satang คือจำนวนเงินหน่วยสตางค์ 100 สตางค์เท่ากับ 1 บาท
type Satang int64

// ParseBaht แปลงข้อความจำนวนเงินหน่วยบาทเป็นสตางค์
// รับได้เฉพาะรูปแบบ "123" หรือ "123.4" หรือ "123.45" เท่านั้น
// ไม่รับค่าติดลบ เพราะทิศทางเงินเข้าออกเก็บแยกในฟิลด์ direction
func ParseBaht(s string) (Satang, error) {
	if s == "" {
		return 0, fmt.Errorf("money: จำนวนเงินว่าง")
	}

	whole, frac, hasFrac := strings.Cut(s, ".")

	baht, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("money: จำนวนเงิน %q ไม่ถูกรูปแบบ", s)
	}
	if baht < 0 || strings.HasPrefix(whole, "-") {
		return 0, fmt.Errorf("money: จำนวนเงินติดลบไม่ได้ (%q)", s)
	}

	const maxBaht = math.MaxInt64 / 100
	if baht > maxBaht {
		return 0, fmt.Errorf("money: จำนวนเงิน %q ใหญ่เกินกว่าที่ระบบเก็บได้", s)
	}

	satang := int64(0)
	if hasFrac {
		if len(frac) == 0 || len(frac) > 2 {
			return 0, fmt.Errorf("money: ทศนิยมของ %q ต้องมี 1 หรือ 2 ตำแหน่ง", s)
		}
		// เติมศูนย์ให้ครบสองตำแหน่ง "5" กลายเป็น "50" คือ 50 สตางค์
		if len(frac) == 1 {
			frac += "0"
		}
		satang, err = strconv.ParseInt(frac, 10, 64)
		if err != nil || satang < 0 {
			return 0, fmt.Errorf("money: ทศนิยมของ %q ไม่ถูกรูปแบบ", s)
		}
	}

	total := baht * 100
	if total > math.MaxInt64-satang {
		return 0, fmt.Errorf("money: จำนวนเงิน %q ใหญ่เกินกว่าที่ระบบเก็บได้", s)
	}

	return Satang(total + satang), nil
}

// String แสดงจำนวนเงินเป็นบาทพร้อมทศนิยมสองตำแหน่งเสมอ
func (s Satang) String() string {
	return fmt.Sprintf("%d.%02d", int64(s)/100, int64(s)%100)
}
