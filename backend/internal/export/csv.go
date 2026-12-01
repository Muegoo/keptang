package export

import (
	"encoding/csv"
	"fmt"
	"io"
	"time"
)

// utf8BOM บอก Excel ว่าไฟล์นี้เป็น UTF-8
// ถ้าไม่ใส่ Excel บนวินโดวส์จะเดาเป็นรหัสอื่นแล้วภาษาไทยเพี้ยนทั้งไฟล์
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func WriteCSV(w io.Writer, rows []Row, loc *time.Location) error {
	if _, err := w.Write(utf8BOM); err != nil {
		return fmt.Errorf("export: เขียน BOM ไม่สำเร็จ: %w", err)
	}

	writer := csv.NewWriter(w)
	if err := writer.Write(columnHeaders); err != nil {
		return fmt.Errorf("export: เขียนหัวตารางไม่สำเร็จ: %w", err)
	}

	for _, r := range rows {
		record := []string{
			r.OccurredAt.In(loc).Format(dateLayout),
			directionLabel(r.Direction),
			sanitizeCSVCell(r.Category),
			sanitizeCSVCell(r.Counterparty),
			sanitizeCSVCell(r.Note),
			r.AmountSatang.String(),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("export: เขียนแถวข้อมูลไม่สำเร็จ: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("export: ปิดไฟล์ CSV ไม่สำเร็จ: %w", err)
	}
	return nil
}

// sanitizeCSVCell ป้องกัน CSV Formula Injection (CWE-1236) เมื่อเปิดไฟล์ใน Excel
func sanitizeCSVCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	default:
		return s
	}
}
