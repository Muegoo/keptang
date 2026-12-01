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

	mu   sync.RWMutex
	keys map[string]crypto.PublicKey
	// fetchedAt คือเวลาที่ดึงกุญแจสำเร็จครั้งล่าสุด ใช้ตัดสินว่า cache ยังสดอยู่ไหม
	fetchedAt time.Time
	// lastAttempt คือเวลาที่ "พยายาม" ดึงครั้งล่าสุด ไม่ว่าจะสำเร็จหรือล้มเหลว
	// แยกจาก fetchedAt เพื่อให้ cooldown มีผลแม้ตอนที่ LINE ตอบ error ต่อเนื่อง
	lastAttempt time.Time
	// refreshing ใช้รวมคำขอดึง JWKS ที่เข้ามาพร้อมกันให้ยิงออกไปแค่ครั้งเดียวโดยไม่ถือ lock ค้างตอนรอ HTTP
	refreshing chan struct{}
	refreshErr error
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
	s.mu.RLock()
	if s.now().Sub(s.fetchedAt) < s.ttl {
		if key, ok := s.keys[kid]; ok {
			s.mu.RUnlock()
			return key, nil
		}
	}
	s.mu.RUnlock()

	for {
		s.mu.Lock()
		if s.now().Sub(s.fetchedAt) < s.ttl {
			if key, ok := s.keys[kid]; ok {
				s.mu.Unlock()
				return key, nil
			}
		}

		if ch := s.refreshing; ch != nil {
			s.mu.Unlock()
			select {
			case <-ch:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			s.mu.RLock()
			key, ok := s.keys[kid]
			err := s.refreshErr
			s.mu.RUnlock()
			if ok {
				return key, nil
			}
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("auth: ไม่พบ public key สำหรับ kid %q", kid)
		}

		withinCooldown := !s.lastAttempt.IsZero() && s.now().Sub(s.lastAttempt) < s.minRefetchInterval
		if withinCooldown {
			s.mu.Unlock()
			return nil, fmt.Errorf("auth: ไม่พบ public key สำหรับ kid %q", kid)
		}

		// บันทึกว่า "พยายามแล้ว" ก่อนยิง request จริง เพื่อให้ cooldown นับรวม
		// ทั้งกรณีสำเร็จและล้มเหลว และปลด lock ระหว่างรอ HTTP
		s.lastAttempt = s.now()
		ch := make(chan struct{})
		s.refreshing = ch
		s.refreshErr = nil
		s.mu.Unlock()

		keys, err := s.fetchKeys()

		s.mu.Lock()
		if err == nil {
			s.keys = keys
			s.fetchedAt = s.now()
		}
		s.refreshErr = err
		s.refreshing = nil
		close(ch)
		key, ok := s.keys[kid]
		s.mu.Unlock()

		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("auth: ไม่พบ public key สำหรับ kid %q", kid)
		}
		return key, nil
	}
}

// fetchKeys ยิงขอ JWKS ด้วย detached context เพื่อไม่ให้ client ที่ตัดการเชื่อมต่อกลางคัน
// ยกเลิกคำขอที่แชร์กันและทำให้ cooldown 60 วินาทีล็อกผู้ใช้คนอื่นไปด้วย
func (s *LineKeySource) fetchKeys() (map[string]crypto.PublicKey, error) {
	timeout := 5 * time.Second
	if s.client != nil && s.client.Timeout > 0 {
		timeout = s.client.Timeout
	}
	fetchCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, fmt.Errorf("auth: สร้าง request ขอ public key ไม่สำเร็จ: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("auth: ขอ public key จาก LINE ไม่สำเร็จ: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth: LINE ตอบรหัส %d ตอนขอ public key", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("auth: อ่านคำตอบ public key ไม่สำเร็จ: %w", err)
	}

	return parseJWKS(body)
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
