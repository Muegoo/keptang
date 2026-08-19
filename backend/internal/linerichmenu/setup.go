package linerichmenu

import (
	"context"
	"fmt"
)

// Setup ทำครบสามขั้นของการติดตั้ง rich menu: สร้างโครง → อัปโหลดรูป → ตั้งเป็นเมนูเริ่มต้น
//
// LINE ไม่มี API ที่ทำสามอย่างนี้ในคำสั่งเดียวและไม่มี transaction ให้ย้อนกลับ
// จึงต้องจัดการสถานะค้างกลางทางเอง โดยแยกความล้มเหลวสองแบบออกจากกัน:
//
//   - อัปโหลดรูปพัง → เมนูที่สร้างไว้ยังไม่มีรูป ใช้งานไม่ได้เลย ต้องลบทิ้ง
//     ไม่งั้นจะเหลือขยะกินโควตาจำนวนเมนูของ OA
//   - ตั้งเมนูเริ่มต้นพัง → เมนูสมบูรณ์แล้ว แค่ยังไม่ถูกเปิดใช้ ห้ามลบ
//     เพราะผู้ใช้ไปเปิดใช้เองใน LINE Official Account Manager ได้
func Setup(ctx context.Context, client *Client, menu Menu, image []byte, contentType string) (string, error) {
	id, err := client.Create(ctx, menu)
	if err != nil {
		return "", err
	}

	if err := client.UploadImage(ctx, id, image, contentType); err != nil {
		if delErr := client.Delete(ctx, id); delErr != nil {
			return "", fmt.Errorf(
				"อัปโหลดรูปไม่สำเร็จ: %w — และลบเมนูเปล่า %s ทิ้งไม่สำเร็จด้วย (%v) ต้องลบเองด้วย: richmenu delete -id %s",
				err, id, delErr, id)
		}
		return "", fmt.Errorf("อัปโหลดรูปไม่สำเร็จ (ลบเมนูเปล่าทิ้งให้แล้ว): %w", err)
	}

	if err := client.SetDefault(ctx, id); err != nil {
		return id, fmt.Errorf(
			"ตั้งเป็นเมนูเริ่มต้นไม่สำเร็จ: %w — เมนู %s สร้างเสร็จสมบูรณ์แล้ว เปิดใช้เองได้ใน LINE Official Account Manager",
			err, id)
	}

	return id, nil
}
