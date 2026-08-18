package auth

import (
	"context"
	"crypto/ecdsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// jwksJSON สร้างเอกสาร JWKS จาก public key ทดสอบ
func jwksJSON(t *testing.T, kid string, pub *ecdsa.PublicKey) string {
	t.Helper()
	doc := map[string]any{
		"keys": []map[string]string{{
			"kty": "EC",
			"crv": "P-256",
			"alg": "ES256",
			"use": "sig",
			"kid": kid,
			"x":   base64.RawURLEncoding.EncodeToString(pub.X.Bytes()),
			"y":   base64.RawURLEncoding.EncodeToString(pub.Y.Bytes()),
		}},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("สร้าง JWKS ทดสอบไม่สำเร็จ: %v", err)
	}
	return string(b)
}

func TestLineKeySourceFetchesAndCaches(t *testing.T) {
	key := newTestKey(t)
	var hits int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		fmt.Fprint(w, jwksJSON(t, testKID, &key.PublicKey))
	}))
	defer server.Close()

	src := NewLineKeySource()
	src.url = server.URL

	for i := 0; i < 3; i++ {
		got, err := src.PublicKey(context.Background(), testKID)
		if err != nil {
			t.Fatalf("ครั้งที่ %d หา key ไม่เจอ: %v", i+1, err)
		}
		if got == nil {
			t.Fatalf("ครั้งที่ %d ได้ key เป็น nil", i+1)
		}
	}

	if n := atomic.LoadInt32(&hits); n != 1 {
		t.Errorf("ยิงไปที่ LINE %d ครั้ง ต้องการ 1 ครั้งเพราะที่เหลือต้องใช้ cache", n)
	}
}

// LINE หมุนกุญแจเป็นระยะ เจอ kid ที่ไม่รู้จักต้องไปดึงใหม่ ไม่ใช่ปฏิเสธทันที
// เว้นแต่ยังอยู่ใน cooldown (ดู TestLineKeySourceCooldownLimitsUnknownKIDFetches) —
// เทสต์นี้จึงต้องเลื่อนนาฬิกาปลอมให้พ้น cooldown ก่อนถามหา kid ใหม่ เพื่อจำลอง
// การหมุนกุญแจจริงของ LINE ที่ไม่ได้เกิดถี่ทุกวินาที ไม่ใช่การโจมตี
func TestLineKeySourceRefetchesOnUnknownKID(t *testing.T) {
	oldKey := newTestKey(t)
	newKey := newTestKey(t)
	var hits int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		if n == 1 {
			fmt.Fprint(w, jwksJSON(t, "kid-เก่า", &oldKey.PublicKey))
			return
		}
		fmt.Fprint(w, jwksJSON(t, "kid-ใหม่", &newKey.PublicKey))
	}))
	defer server.Close()

	now := fixedNow
	src := NewLineKeySource()
	src.url = server.URL
	src.now = func() time.Time { return now }

	if _, err := src.PublicKey(context.Background(), "kid-เก่า"); err != nil {
		t.Fatalf("หา kid เก่าไม่เจอ: %v", err)
	}
	now = now.Add(src.minRefetchInterval + time.Second) // พ้น cooldown แล้ว ถือว่าเวลาผ่านไปจริง
	if _, err := src.PublicKey(context.Background(), "kid-ใหม่"); err != nil {
		t.Fatalf("หา kid ใหม่ไม่เจอ แปลว่าไม่ได้ดึงใหม่: %v", err)
	}
	if n := atomic.LoadInt32(&hits); n != 2 {
		t.Errorf("ยิงไป %d ครั้ง ต้องการ 2 ครั้ง", n)
	}
}

// ผู้โจมตีไม่ต้องมี token ที่ถูกต้องเลยก็เรียก PublicKey ด้วย kid ปลอมได้
// เพราะ keyfunc ถูกเรียกก่อนตรวจลายเซ็นเสมอ ถ้าไม่มี cooldown แต่ละ kid ปลอม
// จะยิงไปที่ LINE จริงหนึ่งครั้ง จนโดน LINE จำกัดอัตราหรือแบน IP ของ server นี้
// เทสต์นี้ตรึงนาฬิกาไว้ที่เดิมแล้วยิง kid ปลอมหลายตัวติดกัน ต้องยิงออกไปแค่ครั้งเดียว
func TestLineKeySourceCooldownLimitsUnknownKIDFetches(t *testing.T) {
	key := newTestKey(t)
	var hits int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		fmt.Fprint(w, jwksJSON(t, testKID, &key.PublicKey))
	}))
	defer server.Close()

	now := fixedNow
	src := NewLineKeySource()
	src.url = server.URL
	src.now = func() time.Time { return now }

	for i := 0; i < 5; i++ {
		unknownKID := fmt.Sprintf("kid-ปลอม-%d", i)
		if _, err := src.PublicKey(context.Background(), unknownKID); err == nil {
			t.Fatalf("ครั้งที่ %d ต้องปฏิเสธ kid ปลอม", i+1)
		}
	}

	if n := atomic.LoadInt32(&hits); n != 1 {
		t.Errorf("ยิงไปที่ LINE %d ครั้ง ต้องการ 1 ครั้งเพราะที่เหลือต้องติด cooldown", n)
	}
}

func TestLineKeySourceExpiresCache(t *testing.T) {
	key := newTestKey(t)
	var hits int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		fmt.Fprint(w, jwksJSON(t, testKID, &key.PublicKey))
	}))
	defer server.Close()

	now := fixedNow
	src := NewLineKeySource()
	src.url = server.URL
	src.ttl = time.Hour
	src.now = func() time.Time { return now }

	if _, err := src.PublicKey(context.Background(), testKID); err != nil {
		t.Fatalf("ครั้งแรกล้มเหลว: %v", err)
	}
	now = now.Add(2 * time.Hour) // cache หมดอายุแล้ว
	if _, err := src.PublicKey(context.Background(), testKID); err != nil {
		t.Fatalf("หลัง cache หมดอายุล้มเหลว: %v", err)
	}

	if n := atomic.LoadInt32(&hits); n != 2 {
		t.Errorf("ยิงไป %d ครั้ง ต้องการ 2 ครั้งเพราะ cache หมดอายุ", n)
	}
}

func TestParseJWKSRejectsPointOffCurve(t *testing.T) {
	// x กับ y ที่ไม่ได้อยู่บนเส้นโค้ง P-256 ต้องถูกปฏิเสธ
	// ไม่งั้นเปิดช่องให้โจมตีแบบ invalid curve
	bad := `{"keys":[{"kty":"EC","crv":"P-256","kid":"k","x":"AQAB","y":"AQAB"}]}`
	if _, err := parseJWKS([]byte(bad)); err == nil {
		t.Fatal("ต้องปฏิเสธจุดที่ไม่อยู่บนเส้นโค้ง")
	}
}

func TestParseJWKSRejectsEmptyDocument(t *testing.T) {
	if _, err := parseJWKS([]byte(`{"keys":[]}`)); err == nil {
		t.Fatal("ต้องปฏิเสธ JWKS ที่ไม่มีกุญแจเลย")
	}
}
