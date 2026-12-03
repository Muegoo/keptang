// Package config อ่านค่าตั้งค่าจาก environment variable
// ไม่มีค่า secret ตัวไหน hardcode อยู่ในโค้ด
package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port          string
	GRPCPort      string
	DatabaseURL   string
	LineChannelID string
	WebOrigin     string
	PaddleOCRURL  string
	CFAccountID   string
	CFAPIToken    string
	CFAIModel     string
}

// Load อ่านค่าจาก environment variable
// คืน error ทันทีถ้าค่าที่จำเป็นหายไป ดีกว่าปล่อยให้ไปพังตอนรันจริง
func Load() (Config, error) {
	cfg := Config{
		Port:          os.Getenv("PORT"),
		GRPCPort:      os.Getenv("GRPC_PORT"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		LineChannelID: os.Getenv("LINE_CHANNEL_ID"),
		WebOrigin:     os.Getenv("WEB_ORIGIN"),
		PaddleOCRURL:  os.Getenv("PADDLE_OCR_URL"),
		CFAccountID:   os.Getenv("CF_ACCOUNT_ID"),
		CFAPIToken:    os.Getenv("CF_API_TOKEN"),
		CFAIModel:     os.Getenv("CF_AI_MODEL"),
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.WebOrigin == "" {
		// ค่าตั้งต้นให้ dev เครื่องอื่นรัน `npm run dev` ได้ทันทีโดยไม่ต้องตั้งอะไรเพิ่ม
		cfg.WebOrigin = "http://localhost:3000"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: ต้องตั้งค่า DATABASE_URL")
	}
	if cfg.LineChannelID == "" {
		return Config{}, fmt.Errorf("config: ต้องตั้งค่า LINE_CHANNEL_ID")
	}
	return cfg, nil
}
