package export

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Muegoo/keptang/backend/internal/money"
)

func bangkok(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatalf("โหลด timezone ไม่สำเร็จ: %v", err)
	}
	return loc
}

func sampleRows() []Row {
	return []Row{
		{
			OccurredAt:   time.Date(2026, 8, 18, 2, 30, 0, 0, time.UTC), // 09:30 ที่กรุงเทพ
			Direction:    "expense",
			Category:     "อาหารและเครื่องดื่ม",
			Counterparty: "ร้านก๋วยเตี๋ยว",
			Note:         "มื้อเที่ยง",
			AmountSatang: money.Satang(25050),
		},
		{
			OccurredAt:   time.Date(2026, 8, 1, 1, 0, 0, 0, time.UTC),
			Direction:    "income",
			Category:     "เงินเดือน",
			Counterparty: "ClickNext",
			AmountSatang: money.Satang(5000000),
		},
	}
}

// Excel บนวินโดวส์อ่าน CSV เป็น UTF-8 ก็ต่อเมื่อไฟล์ขึ้นต้นด้วย BOM
// ถ้าไม่มี ภาษาไทยจะกลายเป็นตัวยึกยือทั้งไฟล์
func TestWriteCSVStartsWithBOM(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSV(&buf, sampleRows(), bangkok(t)); err != nil {
		t.Fatalf("เขียน CSV ไม่สำเร็จ: %v", err)
	}

	if !bytes.HasPrefix(buf.Bytes(), []byte{0xEF, 0xBB, 0xBF}) {
		t.Error("ไฟล์ CSV ต้องขึ้นต้นด้วย UTF-8 BOM ไม่งั้น Excel อ่านภาษาไทยไม่ออก")
	}
}

func TestWriteCSVContent(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSV(&buf, sampleRows(), bangkok(t)); err != nil {
		t.Fatalf("เขียน CSV ไม่สำเร็จ: %v", err)
	}
	out := buf.String()

	want := []string{
		"วันที่",           // หัวตาราง
		"2026-08-18 09:30", // แปลงเป็นเวลาไทยแล้ว
		"รายจ่าย",          // แปลง direction เป็นคำไทย
		"รายรับ",
		"ร้านก๋วยเตี๋ยว",
		"250.50", // จำนวนเงินสองตำแหน่งเสมอ
		"50000.00",
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("ไฟล์ CSV ไม่มี %q\nได้:\n%s", w, out)
		}
	}
}

func TestWriteCSVWithNoRows(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSV(&buf, nil, bangkok(t)); err != nil {
		t.Fatalf("เขียน CSV เปล่าไม่สำเร็จ: %v", err)
	}
	// ต้องยังมีหัวตาราง ผู้ใช้จะได้รู้ว่าไฟล์ไม่ได้เสีย แค่ไม่มีข้อมูล
	if !strings.Contains(buf.String(), "วันที่") {
		t.Error("ไฟล์เปล่าต้องยังมีหัวตาราง")
	}
}

func TestTransferExportLabel(t *testing.T) {
	if got := directionLabel("transfer"); got != "โอนเงิน" {
		t.Fatalf("transfer label=%q; want โอนเงิน", got)
	}
}

func TestWriteCSVSanitizesFormulaInjection(t *testing.T) {
	rows := []Row{
		{
			OccurredAt:   time.Date(2026, 8, 18, 2, 30, 0, 0, time.UTC),
			Direction:    "expense",
			Category:     "=CMD|' /C calc'!A0",
			Counterparty: "+SUM(A1:A2)",
			Note:         "@IMPORTXML(url)",
			AmountSatang: money.Satang(10000),
		},
	}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, rows, bangkok(t)); err != nil {
		t.Fatalf("เขียน CSV ไม่สำเร็จ: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"'=CMD|' /C calc'!A0", "'+SUM(A1:A2)", "'@IMPORTXML(url)"} {
		if !strings.Contains(out, want) {
			t.Errorf("CSV ไม่ได้ escape formula %q\nได้:\n%s", want, out)
		}
	}
}
