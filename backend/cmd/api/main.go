package main

import (
	"context"
	"log"
	"net/http"

	"github.com/Muegoo/keptang/backend/internal/auth"
	"github.com/Muegoo/keptang/backend/internal/config"
	"github.com/Muegoo/keptang/backend/internal/httpapi"
	"github.com/Muegoo/keptang/backend/internal/store"

	// ฝังฐานข้อมูล timezone ไว้ในไบนารีเลย
	// image alpine ไม่มี tzdata ทำให้ time.LoadLocation("Asia/Bangkok") พัง
	// แล้วโค้ด export จะเงียบ ๆ ตกไปใช้ UTC ทำให้เวลาในไฟล์เพี้ยนไป 7 ชั่วโมง
	// โดยไม่มี error ให้ใครเห็น
	_ "time/tzdata"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("โหลดค่าตั้งค่าไม่สำเร็จ: %v", err)
	}

	st, err := store.Open(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("เชื่อมฐานข้อมูลไม่สำเร็จ: %v", err)
	}
	defer st.Close()

	verifier := auth.NewVerifier(cfg.LineChannelID, auth.NewLineKeySource())

	router := httpapi.NewRouter(httpapi.Deps{
		Store:     st,
		Auth:      auth.Middleware(verifier, st),
		WebOrigin: cfg.WebOrigin,
	})

	addr := ":" + cfg.Port
	log.Printf("เริ่มให้บริการที่ %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("เซิร์ฟเวอร์หยุดทำงาน: %v", err)
	}
}
