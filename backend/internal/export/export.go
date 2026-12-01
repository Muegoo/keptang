// Package export สร้างไฟล์ CSV และ Excel จากรายการรายรับรายจ่าย
// ไม่รู้จัก HTTP และไม่รู้จักฐานข้อมูล รับข้อมูลที่เตรียมมาแล้วอย่างเดียว
package export

import (
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
)

type Row struct {
	OccurredAt   time.Time
	Direction    string // "income", "expense" หรือ "transfer"
	Category     string
	Counterparty string
	Note         string
	AmountSatang money.Satang
}

// columnHeaders คือหัวตารางที่ใช้ร่วมกันทั้ง CSV และ Excel
var columnHeaders = []string{"วันที่", "ประเภท", "หมวดหมู่", "คู่ค้า", "บันทึก", "จำนวนเงิน (บาท)"}

const dateLayout = "2006-01-02 15:04"

// directionLabel แปลงค่าที่เก็บในฐานข้อมูลเป็นคำที่คนอ่านเข้าใจ
func directionLabel(direction string) string {
	if direction == "income" {
		return "รายรับ"
	}
	if direction == "transfer" {
		return "โอนเงิน"
	}
	return "รายจ่าย"
}
