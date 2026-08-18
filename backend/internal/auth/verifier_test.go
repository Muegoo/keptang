package auth

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testChannelID = "1234567890"
	testKID       = "test-key-1"
)

var fixedNow = time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)

// fakeKeys คือแหล่ง public key ปลอมสำหรับเทสต์ ไม่ต้องต่อเน็ต
type fakeKeys struct {
	kid string
	pub crypto.PublicKey
}

func (f fakeKeys) PublicKey(_ context.Context, kid string) (crypto.PublicKey, error) {
	if kid != f.kid {
		return nil, fmt.Errorf("ไม่รู้จัก kid %q", kid)
	}
	return f.pub, nil
}

func newTestKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("สร้างกุญแจทดสอบไม่สำเร็จ: %v", err)
	}
	return key
}

func newVerifier(t *testing.T, key *ecdsa.PrivateKey) *Verifier {
	t.Helper()
	v := NewVerifier(testChannelID, fakeKeys{kid: testKID, pub: &key.PublicKey})
	v.now = func() time.Time { return fixedNow }
	return v
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss":  "https://access.line.me",
		"aud":  testChannelID,
		"sub":  "U-abcdef",
		"name": "ธิติวุฒิ",
		"exp":  fixedNow.Add(time.Hour).Unix(),
		"iat":  fixedNow.Add(-time.Minute).Unix(),
	}
}

func signES256(t *testing.T, key *ecdsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("เซ็น token ทดสอบไม่สำเร็จ: %v", err)
	}
	return s
}

func TestVerifyAcceptsValidToken(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	id, err := v.Verify(context.Background(), signES256(t, key, testKID, validClaims()))
	if err != nil {
		t.Fatalf("token ที่ถูกต้องกลับถูกปฏิเสธ: %v", err)
	}
	if id.LineUserID != "U-abcdef" {
		t.Errorf("LineUserID = %q ต้องการ %q", id.LineUserID, "U-abcdef")
	}
	if id.DisplayName != "ธิติวุฒิ" {
		t.Errorf("DisplayName = %q", id.DisplayName)
	}
}

func TestVerifyRejectsWrongAudience(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	claims := validClaims()
	claims["aud"] = "9999999999" // token ของ LINE channel อื่น
	if _, err := v.Verify(context.Background(), signES256(t, key, testKID, claims)); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่ออกให้ channel อื่น")
	}
}

func TestVerifyRejectsWrongIssuer(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	claims := validClaims()
	claims["iss"] = "https://evil.example.com"
	if _, err := v.Verify(context.Background(), signES256(t, key, testKID, claims)); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่ไม่ได้ออกโดย LINE")
	}
}

func TestVerifyRejectsExpiredToken(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	claims := validClaims()
	claims["exp"] = fixedNow.Add(-time.Second).Unix()
	if _, err := v.Verify(context.Background(), signES256(t, key, testKID, claims)); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่หมดอายุแล้ว")
	}
}

func TestVerifyRequiresExpiry(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	claims := validClaims()
	delete(claims, "exp")
	if _, err := v.Verify(context.Background(), signES256(t, key, testKID, claims)); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่ไม่มีวันหมดอายุ")
	}
}

func TestVerifyRejectsUnknownKID(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	if _, err := v.Verify(context.Background(), signES256(t, key, "กุญแจที่ไม่รู้จัก", validClaims())); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่อ้าง kid ที่หาไม่เจอ")
	}
}

// ช่องโหว่คลาสสิก: ผู้โจมตีเปลี่ยน alg เป็น HMAC แล้วเซ็นด้วย public key ที่เปิดเผยอยู่แล้ว
// ถ้าเราไม่ล็อกว่ารับเฉพาะ ES256 ระบบจะยอมรับ token ปลอมทันที
func TestVerifyRejectsAlgorithmConfusion(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims())
	tok.Header["kid"] = testKID
	signed, err := tok.SignedString([]byte("ความลับที่ผู้โจมตีเดาเอง"))
	if err != nil {
		t.Fatalf("สร้าง token HS256 ไม่สำเร็จ: %v", err)
	}

	if _, err := v.Verify(context.Background(), signed); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่ใช้อัลกอริทึมอื่นนอกจาก ES256")
	}
}

func TestVerifyRejectsNoneAlgorithm(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	tok := jwt.NewWithClaims(jwt.SigningMethodNone, validClaims())
	tok.Header["kid"] = testKID
	signed, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("สร้าง token alg=none ไม่สำเร็จ: %v", err)
	}

	if _, err := v.Verify(context.Background(), signed); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่ไม่มีลายเซ็น")
	}
}

func TestVerifyRejectsTamperedPayload(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	signed := signES256(t, key, testKID, validClaims())
	parts := strings.Split(signed, ".")
	if len(parts) != 3 {
		t.Fatalf("token ทดสอบมี %d ส่วน", len(parts))
	}
	// แก้ payload หนึ่งตัวอักษร ลายเซ็นเดิมต้องใช้ไม่ได้แล้ว
	payload := []byte(parts[1])
	if payload[0] == 'A' {
		payload[0] = 'B'
	} else {
		payload[0] = 'A'
	}
	tampered := parts[0] + "." + string(payload) + "." + parts[2]

	if _, err := v.Verify(context.Background(), tampered); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่ payload ถูกแก้")
	}
}

func TestVerifyRejectsEmptySubject(t *testing.T) {
	key := newTestKey(t)
	v := newVerifier(t, key)

	claims := validClaims()
	claims["sub"] = ""
	if _, err := v.Verify(context.Background(), signES256(t, key, testKID, claims)); err == nil {
		t.Fatal("ต้องปฏิเสธ token ที่ไม่มี sub เพราะไม่รู้ว่าเป็นใคร")
	}
}
