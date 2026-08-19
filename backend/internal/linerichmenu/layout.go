package linerichmenu

import "fmt"

// LiffURL ประกอบ URL ที่เปิดแอป LIFF ของเรา
// path ต่อท้ายได้เพราะ LIFF ส่งส่วนที่เกินจาก LIFF ID ต่อไปให้ Endpoint URL ของแอป
func LiffURL(liffID, path string) string {
	return "https://liff.line.me/" + liffID + path
}

// button คือปุ่มหนึ่งช่องบนเมนู — เก็บแค่ข้อความกับ path ส่วนพิกัดคำนวณทีหลัง
type button struct {
	label string
	path  string
}

// layouts คือผังปุ่มที่รองรับ เรียงจากซ้ายไปขวา
var layouts = map[string][]button{
	"single": {
		{label: "เปิด slipjot", path: ""},
	},
	"three": {
		{label: "รายการ", path: "/transactions"},
		{label: "บันทึกใหม่", path: "/transactions/new"},
		{label: "หมวดหมู่", path: "/categories"},
	},
}

// BuildMenu สร้างโครงเมนูที่ทุกปุ่มเปิด LIFF ของเรา โดยแบ่งความกว้างของรูปเท่า ๆ กัน
//
// ปุ่มสุดท้ายกินเศษที่หารไม่ลงตัวไปด้วย เพราะถ้าใช้ความกว้างเท่ากันทุกปุ่มตรง ๆ
// (เช่น 2500/3 = 833 สามปุ่มได้ 2499) จะเหลือแถบขวาสุดกว้าง 1 พิกเซลที่กดแล้วไม่มีอะไรเกิดขึ้น
func BuildMenu(layout, liffID string, size Size) (Menu, error) {
	if liffID == "" {
		return Menu{}, fmt.Errorf("linerichmenu: ต้องระบุ LIFF ID")
	}

	buttons, ok := layouts[layout]
	if !ok {
		return Menu{}, fmt.Errorf("linerichmenu: ไม่รู้จัก layout %q (รองรับ single, three)", layout)
	}

	areas := make([]Area, 0, len(buttons))
	columnWidth := size.Width / len(buttons)
	for i, b := range buttons {
		x := columnWidth * i
		width := columnWidth
		if i == len(buttons)-1 {
			width = size.Width - x
		}

		areas = append(areas, Area{
			Bounds: Bounds{X: x, Y: 0, Width: width, Height: size.Height},
			Action: Action{Type: "uri", Label: b.label, URI: LiffURL(liffID, b.path)},
		})
	}

	return Menu{
		Size:        size,
		Selected:    true,
		Name:        "slipjot",
		ChatBarText: "เปิด slipjot",
		Areas:       areas,
	}, nil
}
