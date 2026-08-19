package export

import (
	"fmt"
	"io"
	"time"

	"github.com/xuri/excelize/v2"
)

const sheetName = "รายการ"

// WriteXLSX สร้างไฟล์ Excel หนึ่งชีต
//
// จำนวนเงินเขียนเป็นตัวเลขไม่ใช่ข้อความ เพราะผู้ใช้ต้องเอาไปบวกลบใน Excel ได้
// การหารด้วย 100 ตรงนี้เป็นการแปลงที่ขอบระบบเพื่อแสดงผลเท่านั้น
// ค่าที่เก็บในฐานข้อมูลยังเป็นจำนวนเต็มสตางค์เสมอ
func WriteXLSX(w io.Writer, rows []Row, loc *time.Location) error {
	f := excelize.NewFile()
	defer f.Close()

	index, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("export: สร้างชีตไม่สำเร็จ: %w", err)
	}
	f.SetActiveSheet(index)
	if err := f.DeleteSheet("Sheet1"); err != nil {
		return fmt.Errorf("export: ลบชีตเปล่าไม่สำเร็จ: %w", err)
	}

	for i, header := range columnHeaders {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return fmt.Errorf("export: หาตำแหน่งหัวตารางไม่สำเร็จ: %w", err)
		}
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return fmt.Errorf("export: เขียนหัวตารางไม่สำเร็จ: %w", err)
		}
	}

	for rowIndex, r := range rows {
		line := rowIndex + 2 // แถวที่ 1 คือหัวตาราง
		values := []any{
			r.OccurredAt.In(loc).Format(dateLayout),
			directionLabel(r.Direction),
			r.Category,
			r.Counterparty,
			r.Note,
			float64(r.AmountSatang) / 100,
		}
		for col, v := range values {
			cell, err := excelize.CoordinatesToCellName(col+1, line)
			if err != nil {
				return fmt.Errorf("export: หาตำแหน่งช่องไม่สำเร็จ: %w", err)
			}
			if err := f.SetCellValue(sheetName, cell, v); err != nil {
				return fmt.Errorf("export: เขียนข้อมูลไม่สำเร็จ: %w", err)
			}
		}
	}

	// รูปแบบตัวเลขสองตำแหน่งพร้อมตัวคั่นหลักพัน
	moneyStyle, err := f.NewStyle(&excelize.Style{NumFmt: 4})
	if err != nil {
		return fmt.Errorf("export: สร้างรูปแบบตัวเลขไม่สำเร็จ: %w", err)
	}
	if err := f.SetColStyle(sheetName, "F", moneyStyle); err != nil {
		return fmt.Errorf("export: ใส่รูปแบบตัวเลขไม่สำเร็จ: %w", err)
	}

	widths := map[string]float64{"A": 18, "B": 10, "C": 22, "D": 24, "E": 28, "F": 16}
	for col, width := range widths {
		if err := f.SetColWidth(sheetName, col, col, width); err != nil {
			return fmt.Errorf("export: ตั้งความกว้างคอลัมน์ไม่สำเร็จ: %w", err)
		}
	}

	if err := f.Write(w); err != nil {
		return fmt.Errorf("export: บันทึกไฟล์ Excel ไม่สำเร็จ: %w", err)
	}
	return nil
}
