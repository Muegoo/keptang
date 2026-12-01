// คำสั่งตั้งค่า rich menu ของ LINE OA ให้เปิดแอป LIFF
//
// ทำไมเป็น CLI ไม่ใช่ endpoint ใน API: rich menu เป็นสถานะระดับบัญชี OA ทั้งบัญชี
// ไม่ใช่ข้อมูลรายคน ถ้าเปิดเป็น endpoint ใต้ /api/ ผู้ใช้ทุกคนที่ล็อกอินได้จะลบหรือ
// เปลี่ยนเมนูของทั้งระบบได้ เพราะระบบนี้ไม่มีแนวคิด admin — และจะทำให้เซิร์ฟเวอร์ที่
// ผู้ใช้ยิงถึงต้องถือ channel access token ไว้ตลอดเวลาโดยไม่จำเป็น
//
// วิธีใช้:
//
//	export LINE_CHANNEL_ACCESS_TOKEN=...
//	richmenu create -image menu.png -liff-id 1234567890-AbCdEfGh
//	richmenu create -image menu.png -liff-id ... -layout three
//	richmenu list
//	richmenu delete -id richmenu-xxxxxxxx
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Muegoo/keptang/backend/internal/linerichmenu"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "ผิดพลาด: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return fmt.Errorf("ต้องระบุคำสั่ง")
	}

	// อ่าน token จาก env เท่านั้น ไม่รับเป็น flag เพราะค่าที่ส่งผ่าน flag จะโผล่ใน
	// shell history และใน ps ของผู้ใช้อื่นบนเครื่องเดียวกัน
	token := os.Getenv("LINE_CHANNEL_ACCESS_TOKEN")
	if token == "" {
		return fmt.Errorf("ต้องตั้งค่า LINE_CHANNEL_ACCESS_TOKEN (จาก Messaging API channel ไม่ใช่ LINE Login channel)")
	}
	client := linerichmenu.New(token)
	ctx := context.Background()

	switch args[0] {
	case "create":
		return runCreate(ctx, client, args[1:])
	case "list":
		return runList(ctx, client)
	case "delete":
		return runDelete(ctx, client, args[1:])
	default:
		printUsage()
		return fmt.Errorf("ไม่รู้จักคำสั่ง %q", args[0])
	}
}

func printUsage() {
	fmt.Fprint(os.Stderr, `วิธีใช้: richmenu <คำสั่ง> [ตัวเลือก]

คำสั่ง:
  create   สร้าง rich menu อัปโหลดรูป แล้วตั้งเป็นเมนูเริ่มต้นของผู้ใช้ทุกคน
  list     ดูเมนูทั้งหมดที่มีอยู่ใน OA นี้
  delete   ลบเมนูตาม id

ต้องตั้ง environment variable LINE_CHANNEL_ACCESS_TOKEN ก่อนใช้ทุกคำสั่ง
`)
}

func runCreate(ctx context.Context, client *linerichmenu.Client, args []string) error {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	imagePath := fs.String("image", "", "ไฟล์รูปเมนู (.png หรือ .jpg)")
	defaultLiffID := os.Getenv("LIFF_ID")
	if defaultLiffID == "" {
		defaultLiffID = os.Getenv("NEXT_PUBLIC_LIFF_ID")
	}
	liffID := fs.String("liff-id", defaultLiffID, "LIFF ID (ค่าตั้งต้นอ่านจาก LIFF_ID หรือ NEXT_PUBLIC_LIFF_ID)")
	layout := fs.String("layout", "single", "ผังปุ่ม: single (ทั้งรูปเป็นปุ่มเดียว) หรือ three (สามปุ่ม)")
	width := fs.Int("width", 2500, "ความกว้างของรูปเป็นพิกเซล")
	height := fs.Int("height", 1686, "ความสูงของรูปเป็นพิกเซล (2500x1686 เต็ม, 2500x843 ครึ่ง)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *imagePath == "" {
		return fmt.Errorf("ต้องระบุ -image")
	}
	if *liffID == "" {
		return fmt.Errorf("ต้องระบุ -liff-id หรือตั้ง LIFF_ID")
	}

	contentType, err := imageContentType(*imagePath)
	if err != nil {
		return err
	}
	image, err := os.ReadFile(*imagePath)
	if err != nil {
		return fmt.Errorf("อ่านไฟล์รูปไม่สำเร็จ: %w", err)
	}

	menu, err := linerichmenu.BuildMenu(*layout, *liffID, linerichmenu.Size{Width: *width, Height: *height})
	if err != nil {
		return err
	}

	id, err := linerichmenu.Setup(ctx, client, menu, image, contentType)
	if err != nil {
		return err
	}

	fmt.Printf("ติดตั้งเมนู %s เรียบร้อย (%d ปุ่ม) — เปิดแชท OA ในแอป LINE เพื่อดูผล\n",
		id, len(menu.Areas))
	return nil
}

func runList(ctx context.Context, client *linerichmenu.Client) error {
	menus, err := client.List(ctx)
	if err != nil {
		return err
	}
	if len(menus) == 0 {
		fmt.Println("ยังไม่มี rich menu ใน OA นี้")
		return nil
	}
	for _, m := range menus {
		fmt.Printf("%s\t%s\t%s\n", m.RichMenuID, m.Name, m.ChatBarText)
	}
	return nil
}

func runDelete(ctx context.Context, client *linerichmenu.Client, args []string) error {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	id := fs.String("id", "", "rich menu id ที่ต้องการลบ")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id == "" {
		return fmt.Errorf("ต้องระบุ -id (ดูรายการได้จาก richmenu list)")
	}

	if err := client.Delete(ctx, *id); err != nil {
		return err
	}
	fmt.Printf("ลบเมนู %s แล้ว\n", *id)
	return nil
}

// imageContentType เดาชนิดไฟล์จากนามสกุล
// LINE รับเฉพาะ PNG กับ JPEG — ส่วนกฎเรื่องขนาดและน้ำหนักไฟล์ปล่อยให้ LINE ตรวจเอง
// แล้วแสดงข้อความที่ LINE ตอบกลับมา จะได้ไม่มีกฎสองชุดที่เพี้ยนจากกัน
func imageContentType(path string) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png", nil
	case ".jpg", ".jpeg":
		return "image/jpeg", nil
	default:
		return "", fmt.Errorf("รองรับเฉพาะไฟล์ .png และ .jpg (ได้ %q)", filepath.Ext(path))
	}
}
