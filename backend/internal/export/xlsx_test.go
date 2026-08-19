package export

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestWriteXLSXProducesReadableFile(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteXLSX(&buf, sampleRows(), bangkok(t)); err != nil {
		t.Fatalf("เขียน Excel ไม่สำเร็จ: %v", err)
	}

	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatalf("เปิดไฟล์ที่เขียนไม่ได้: %v", err)
	}
	defer f.Close()

	sheet := f.GetSheetName(0)

	header, err := f.GetCellValue(sheet, "A1")
	if err != nil {
		t.Fatalf("อ่านช่อง A1 ไม่สำเร็จ: %v", err)
	}
	if header != "วันที่" {
		t.Errorf("A1 = %q ต้องการ %q", header, "วันที่")
	}

	date, err := f.GetCellValue(sheet, "A2")
	if err != nil {
		t.Fatalf("อ่านช่อง A2 ไม่สำเร็จ: %v", err)
	}
	if date != "2026-08-18 09:30" {
		t.Errorf("A2 = %q ต้องเป็นเวลาไทย", date)
	}

	kind, err := f.GetCellValue(sheet, "B2")
	if err != nil {
		t.Fatalf("อ่านช่อง B2 ไม่สำเร็จ: %v", err)
	}
	if kind != "รายจ่าย" {
		t.Errorf("B2 = %q", kind)
	}

	counterparty, err := f.GetCellValue(sheet, "D2")
	if err != nil {
		t.Fatalf("อ่านช่อง D2 ไม่สำเร็จ: %v", err)
	}
	if counterparty != "ร้านก๋วยเตี๋ยว" {
		t.Errorf("D2 = %q", counterparty)
	}
}

func TestWriteXLSXWithNoRows(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteXLSX(&buf, nil, bangkok(t)); err != nil {
		t.Fatalf("เขียน Excel เปล่าไม่สำเร็จ: %v", err)
	}

	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatalf("เปิดไฟล์เปล่าไม่ได้: %v", err)
	}
	defer f.Close()

	header, err := f.GetCellValue(f.GetSheetName(0), "A1")
	if err != nil {
		t.Fatalf("อ่านช่อง A1 ไม่สำเร็จ: %v", err)
	}
	if header != "วันที่" {
		t.Error("ไฟล์เปล่าต้องยังมีหัวตาราง")
	}
}
