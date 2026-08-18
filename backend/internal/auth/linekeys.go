package auth

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"
)

// lineJWKSURL คือที่อยู่ public key ของ LINE ที่ใช้ตรวจลายเซ็น ID token
const lineJWKSURL = "https://api.line.me/oauth2/v2.1/certs"

// LineKeySource ดึง public key ของ LINE มาเก็บไว้ในหน่วยความจำ
// ถ้าดึงใหม่ทุก request จะช้าและโดน LINE จำกัดอัตรา จึง cache ไว้
type LineKeySource struct {
	url    string
	client *http.Client
	ttl    time.Duration
	now    func() time.Time

	// minRefetchInterval กันไม่ให้ kid ที่ไม่รู้จักยิงไปที่ LINE ซ้ำ ๆ
	// keyfunc ของไลบรารี jwt ถูกเรียกก่อนตรวจลายเซ็นเสมอ ดังนั้นใครก็ส่ง
	// kid ปลอมมาให้ PublicKey ได้โดยไม่ต้องมี token ที่ถูกต้องเลย ถ้าไม่กันไว้
	// ผู้โจมตีจะบังคับให้ server นี้ยิง request ไปหา LINE รัวๆ จนโดน rate-limit
	// หรือแบน IP ซึ่งพัง login ของผู้ใช้จริงทุกคน
	minRefetchInterval time.Duration

	mu   sync.Mutex
	keys map[string]crypto.PublicKey
	// fetchedAt คือเวลาที่ดึงกุญแจสำเร็จครั้งล่าสุด ใช้ตัดสินว่า cache ยังสดอยู่ไหม
	fetchedAt time.Time
	// lastAttempt คือเวลาที่ "พยายาม" ดึงครั้งล่าสุด ไม่ว่าจะสำเร็จหรือล้มเหลว
	// แยกจาก fetchedAt เพื่อให้ cooldown มีผลแม้ตอนที่ LINE ตอบ error ต่อเนื่อง
	lastAttempt time.Time
}

func NewLineKeySource() *LineKeySource {
	return &LineKeySource{
		url:                lineJWKSURL,
		client:             &http.Client{Timeout: 5 * time.Second},
		ttl:                12 * time.Hour,
		now:                time.Now,
		minRefetchInterval: time.Minute,
	}
}

// PublicKey หา key จาก kid
// ถ้าไม่มีใน cache หรือ cache หมดอายุ จะไปดึงใหม่หนึ่งครั้ง
// การไม่เจอ kid แปลว่า LINE อาจหมุนกุญแจ จึงต้องลองดึงใหม่ ไม่ใช่ปฏิเสธทันที
// แต่ถ้าเพิ่งพยายามดึงไปเมื่อไม่นานนี้ (ยังอยู่ใน cooldown) จะปฏิเสธทันที
// โดยไม่ยิงซ้ำ กัน kid ปลอมจากผู้โจมตีที่ไม่มี token ก็ยัดใส่ PublicKey ได้
func (s *LineKeySource) PublicKey(ctx context.Context, kid string) (crypto.PublicKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fresh := s.now().Sub(s.fetchedAt) < s.ttl
	if fresh {
		if key, ok := s.keys[kid]; ok {
			return key, nil
		}
	}

	withinCooldown := !s.lastAttempt.IsZero() && s.now().Sub(s.lastAttempt) < s.minRefetchInterval
	if withinCooldown {
		return nil, fmt.Errorf("auth: ไม่พบ public key สำหรับ kid %q", kid)
	}

	if err := s.refresh(ctx); err != nil {
		return nil, err
	}
	key, ok := s.keys[kid]
	if !ok {
		return nil, fmt.Errorf("auth: ไม่พบ public key สำหรับ kid %q", kid)
	}
	return key, nil
}

// refresh ต้องถูกเรียกขณะถือ s.mu อยู่แล้ว
func (s *LineKeySource) refresh(ctx context.Context) error {
	// บันทึกว่า "พยายามแล้ว" ก่อนยิง request จริง เพื่อให้ cooldown นับรวม
	// ทั้งกรณีสำเร็จและล้มเหลว ไม่งั้น upstream ที่ตอบ error ต่อเนื่องจะหลุด cooldown ทุกครั้ง
	s.lastAttempt = s.now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return fmt.Errorf("auth: สร้าง request ขอ public key ไม่สำเร็จ: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("auth: ขอ public key จาก LINE ไม่สำเร็จ: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth: LINE ตอบรหัส %d ตอนขอ public key", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("auth: อ่านคำตอบ public key ไม่สำเร็จ: %w", err)
	}

	keys, err := parseJWKS(body)
	if err != nil {
		return err
	}

	s.keys = keys
	s.fetchedAt = s.now()
	return nil
}

// parseJWKS แปลงเอกสาร JWKS เป็นแผนที่ kid → public key
// รับเฉพาะกุญแจ EC บนเส้นโค้ง P-256 เพราะ LINE เซ็นด้วย ES256 เท่านั้น
func parseJWKS(data []byte) (map[string]crypto.PublicKey, error) {
	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Crv string `json:"crv"`
			Kid string `json:"kid"`
			X   string `json:"x"`
			Y   string `json:"y"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("auth: อ่านเอกสาร JWKS ไม่สำเร็จ: %w", err)
	}

	keys := make(map[string]crypto.PublicKey)
	for _, k := range doc.Keys {
		if k.Kty != "EC" || k.Crv != "P-256" || k.Kid == "" {
			continue
		}

		x, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil {
			return nil, fmt.Errorf("auth: ค่า x ของ kid %q ไม่ถูกรูปแบบ: %w", k.Kid, err)
		}
		y, err := base64.RawURLEncoding.DecodeString(k.Y)
		if err != nil {
			return nil, fmt.Errorf("auth: ค่า y ของ kid %q ไม่ถูกรูปแบบ: %w", k.Kid, err)
		}

		pub := &ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     new(big.Int).SetBytes(x),
			Y:     new(big.Int).SetBytes(y),
		}
		// จุดที่ไม่อยู่บนเส้นโค้งเปิดช่องให้โจมตีแบบ invalid curve
		if !pub.Curve.IsOnCurve(pub.X, pub.Y) {
			return nil, fmt.Errorf("auth: กุญแจ kid %q ไม่ได้อยู่บนเส้นโค้ง P-256", k.Kid)
		}
		keys[k.Kid] = pub
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("auth: เอกสาร JWKS ไม่มีกุญแจที่ใช้ได้เลย")
	}
	return keys, nil
}
