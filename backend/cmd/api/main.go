package main

import (
	"context"
	"log"
	"net/http"

	"github.com/Muegoo/slipjot/backend/internal/config"
	"github.com/Muegoo/slipjot/backend/internal/httpapi"
	"github.com/Muegoo/slipjot/backend/internal/store"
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

	router := httpapi.NewRouter(httpapi.Deps{})

	addr := ":" + cfg.Port
	log.Printf("เริ่มให้บริการที่ %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("เซิร์ฟเวอร์หยุดทำงาน: %v", err)
	}
}
