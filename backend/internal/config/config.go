// Package config อ่านค่าตั้งค่าจาก environment variable
// ไม่มีค่า secret ตัวไหน hardcode อยู่ในโค้ด
package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port          string
	DatabaseURL   string
	LineChannelID string
}

// Load อ่านค่าจาก environment variable
// คืน error ทันทีถ้าค่าที่จำเป็นหายไป ดีกว่าปล่อยให้ไปพังตอนรันจริง
func Load() (Config, error) {
	cfg := Config{
		Port:          os.Getenv("PORT"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		LineChannelID: os.Getenv("LINE_CHANNEL_ID"),
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: ต้องตั้งค่า DATABASE_URL")
	}
	if cfg.LineChannelID == "" {
		return Config{}, fmt.Errorf("config: ต้องตั้งค่า LINE_CHANNEL_ID")
	}
	return cfg, nil
}
