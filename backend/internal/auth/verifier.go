// Package auth ตรวจสอบตัวตนของผู้ใช้ที่มาจาก LIFF
package auth

import (
	"context"
	"crypto"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// lineIssuer คือค่า iss ที่ LINE ใส่มาใน ID token เสมอ
const lineIssuer = "https://access.line.me"

// Identity คือตัวตนที่ผ่านการตรวจลายเซ็นแล้ว
// ค่าในนี้เชื่อถือได้ ต่างจากอะไรก็ตามที่ client ส่งมาใน body
type Identity struct {
	LineUserID  string
	DisplayName string
}

// PublicKeySource หา public key จาก kid ที่ระบุในหัวของ token
type PublicKeySource interface {
	PublicKey(ctx context.Context, kid string) (crypto.PublicKey, error)
}

type Verifier struct {
	channelID string
	keys      PublicKeySource
	now       func() time.Time
}

func NewVerifier(channelID string, keys PublicKeySource) *Verifier {
	return &Verifier{
		channelID: channelID,
		keys:      keys,
		now:       time.Now,
	}
}

type lineClaims struct {
	jwt.RegisteredClaims
	Name string `json:"name"`
}

// Verify ตรวจ ID token แล้วคืนตัวตนที่เชื่อถือได้
//
// ตรวจสี่อย่างพร้อมกัน ขาดข้อใดข้อหนึ่งไม่ได้:
//  1. ลายเซ็นถูกต้อง และเป็น ES256 เท่านั้น (กันการสลับอัลกอริทึม)
//  2. ผู้ออกคือ LINE
//  3. ออกให้ channel ของเรา ไม่ใช่ของแอปอื่น
//  4. ยังไม่หมดอายุ และต้องมีวันหมดอายุ
func (v *Verifier) Verify(ctx context.Context, idToken string) (Identity, error) {
	claims := &lineClaims{}

	_, err := jwt.ParseWithClaims(idToken, claims,
		func(token *jwt.Token) (any, error) {
			kid, _ := token.Header["kid"].(string)
			if kid == "" {
				return nil, errors.New("token ไม่ได้ระบุ kid")
			}
			return v.keys.PublicKey(ctx, kid)
		},
		jwt.WithValidMethods([]string{"ES256"}),
		jwt.WithIssuer(lineIssuer),
		jwt.WithAudience(v.channelID),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(v.now),
	)
	if err != nil {
		return Identity{}, fmt.Errorf("auth: ตรวจ ID token ไม่ผ่าน: %w", err)
	}

	if claims.Subject == "" {
		return Identity{}, errors.New("auth: ID token ไม่มี sub จึงไม่รู้ว่าเป็นใคร")
	}

	return Identity{
		LineUserID:  claims.Subject,
		DisplayName: claims.Name,
	}, nil
}
