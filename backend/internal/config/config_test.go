package config

import "testing"

func TestLoadReadsEnv(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("LINE_CHANNEL_ID", "1234567890")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() คืน error: %v", err)
	}
	if cfg.Port != "9000" {
		t.Errorf("Port = %q ต้องการ %q", cfg.Port, "9000")
	}
	if cfg.DatabaseURL != "postgres://localhost/test" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.LineChannelID != "1234567890" {
		t.Errorf("LineChannelID = %q", cfg.LineChannelID)
	}
}

func TestLoadDefaultsPort(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("LINE_CHANNEL_ID", "1234567890")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() คืน error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q ต้องการค่าตั้งต้น %q", cfg.Port, "8080")
	}
}

func TestLoadFailsWithoutDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("LINE_CHANNEL_ID", "1234567890")

	if _, err := Load(); err == nil {
		t.Fatal("ต้องคืน error เมื่อไม่มี DATABASE_URL แต่ไม่คืน")
	}
}

func TestLoadFailsWithoutChannelID(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("LINE_CHANNEL_ID", "")

	if _, err := Load(); err == nil {
		t.Fatal("ต้องคืน error เมื่อไม่มี LINE_CHANNEL_ID แต่ไม่คืน")
	}
}

func TestLoadDefaultsWebOrigin(t *testing.T) {
	t.Setenv("WEB_ORIGIN", "")
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("LINE_CHANNEL_ID", "1234567890")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() คืน error: %v", err)
	}
	if cfg.WebOrigin != "http://localhost:3000" {
		t.Errorf("WebOrigin = %q ต้องการค่าตั้งต้น %q", cfg.WebOrigin, "http://localhost:3000")
	}
}

func TestLoadReadsWebOrigin(t *testing.T) {
	t.Setenv("WEB_ORIGIN", "https://keptang.example.com")
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("LINE_CHANNEL_ID", "1234567890")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() คืน error: %v", err)
	}
	if cfg.WebOrigin != "https://keptang.example.com" {
		t.Errorf("WebOrigin = %q", cfg.WebOrigin)
	}
}
