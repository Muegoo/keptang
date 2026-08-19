// Package linerichmenu คุยกับ Messaging API ของ LINE เรื่อง rich menu อย่างเดียว
//
// แยกจาก package auth เพราะใช้ channel คนละตัวกัน — auth ตรวจ ID token ที่ออกโดย
// LINE Login channel ส่วน rich menu อยู่กับ Messaging API channel ที่มี access token
// เป็นความลับ ปนกันแล้วจะสับสนว่า credential ตัวไหนใช้กับอะไร
package linerichmenu

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultAPIBase  = "https://api.line.me"
	defaultDataBase = "https://api-data.line.me"
)

type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Bounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Action struct {
	Type  string `json:"type"`
	Label string `json:"label,omitempty"`
	URI   string `json:"uri,omitempty"`
}

type Area struct {
	Bounds Bounds `json:"bounds"`
	Action Action `json:"action"`
}

// Menu คือรูปแบบที่ LINE รับตอนสร้าง rich menu
// ชื่อฟิลด์ใน json tag ต้องเป็น camelCase ตามที่ LINE กำหนดเป๊ะ ๆ
type Menu struct {
	Size        Size   `json:"size"`
	Selected    bool   `json:"selected"`
	Name        string `json:"name"`
	ChatBarText string `json:"chatBarText"`
	Areas       []Area `json:"areas"`
}

type MenuSummary struct {
	RichMenuID  string `json:"richMenuId"`
	Name        string `json:"name"`
	ChatBarText string `json:"chatBarText"`
}

type Client struct {
	token string
	// แยกสอง host เพราะ LINE ให้อัปโหลดรูปที่ api-data.line.me ส่วนที่เหลืออยู่ที่ api.line.me
	// เป็น field ที่ไม่ export เพื่อให้เทสต์ในแพ็กเกจนี้ชี้ไป httptest ได้โดยไม่เปิดให้ที่อื่นแก้
	apiBase    string
	dataBase   string
	httpClient *http.Client
}

func New(channelAccessToken string) *Client {
	return &Client{
		token:      channelAccessToken,
		apiBase:    defaultAPIBase,
		dataBase:   defaultDataBase,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// do ยิง request แล้วแปลง error ของ LINE เป็น error ของ Go
//
// จงใจไม่ตรวจกฎเรื่องขนาดรูปหรือน้ำหนักไฟล์เองในฝั่งนี้ เพราะกฎพวกนั้นเป็นของ LINE
// ถ้าลอกมาไว้ที่นี่แล้ววันหนึ่ง LINE แก้ กฎสองชุดจะเพี้ยนจากกันโดยไม่มีใครรู้
// หน้าที่ของเราคือส่งข้อความที่ LINE บอกกลับไปให้ผู้ใช้เห็นครบ
func (c *Client) do(req *http.Request) ([]byte, error) {
	req.Header.Set("Authorization", "Bearer "+c.token)

	res, err := c.httpClient.Do(req)
	if err != nil {
		// error ของ net/http มี URL อยู่ในข้อความแต่ไม่มี header จึงไม่หลุด token
		return nil, fmt.Errorf("linerichmenu: ติดต่อ LINE ไม่สำเร็จ: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("linerichmenu: อ่านคำตอบจาก LINE ไม่สำเร็จ: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("linerichmenu: LINE ตอบ %d: %s", res.StatusCode, lineErrorMessage(body))
	}
	return body, nil
}

// lineErrorMessage ดึงข้อความจาก error body ของ LINE ซึ่งมีรูปแบบ
// {"message":"...","details":[{"message":"...","property":"..."}]}
// ถ้าแกะไม่ได้ก็คืน body ดิบ ดีกว่ากลืนแล้วเหลือแค่รหัสสถานะให้เดาเอง
func lineErrorMessage(body []byte) string {
	var parsed struct {
		Message string `json:"message"`
		Details []struct {
			Message  string `json:"message"`
			Property string `json:"property"`
		} `json:"details"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || parsed.Message == "" {
		return string(body)
	}

	msg := parsed.Message
	for _, d := range parsed.Details {
		msg += fmt.Sprintf(" (%s: %s)", d.Property, d.Message)
	}
	return msg
}

func (c *Client) Create(ctx context.Context, menu Menu) (string, error) {
	payload, err := json.Marshal(menu)
	if err != nil {
		return "", fmt.Errorf("linerichmenu: แปลงเมนูเป็น JSON ไม่สำเร็จ: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.apiBase+"/v2/bot/richmenu", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("linerichmenu: สร้าง request ไม่สำเร็จ: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	body, err := c.do(req)
	if err != nil {
		return "", err
	}

	var created struct {
		RichMenuID string `json:"richMenuId"`
	}
	if err := json.Unmarshal(body, &created); err != nil {
		return "", fmt.Errorf("linerichmenu: อ่าน richMenuId จากคำตอบไม่สำเร็จ: %w", err)
	}
	return created.RichMenuID, nil
}

// UploadImage อัปโหลดรูปของ rich menu — อยู่คนละ host กับ endpoint อื่นทั้งหมด
func (c *Client) UploadImage(ctx context.Context, richMenuID string, image []byte, contentType string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.dataBase+"/v2/bot/richmenu/"+richMenuID+"/content", bytes.NewReader(image))
	if err != nil {
		return fmt.Errorf("linerichmenu: สร้าง request ไม่สำเร็จ: %w", err)
	}
	req.Header.Set("Content-Type", contentType)

	_, err = c.do(req)
	return err
}

// SetDefault ตั้งเมนูนี้เป็นเมนูเริ่มต้นของผู้ใช้ทุกคนใน OA
func (c *Client) SetDefault(ctx context.Context, richMenuID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.apiBase+"/v2/bot/user/all/richmenu/"+richMenuID, nil)
	if err != nil {
		return fmt.Errorf("linerichmenu: สร้าง request ไม่สำเร็จ: %w", err)
	}

	_, err = c.do(req)
	return err
}

func (c *Client) List(ctx context.Context) ([]MenuSummary, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiBase+"/v2/bot/richmenu/list", nil)
	if err != nil {
		return nil, fmt.Errorf("linerichmenu: สร้าง request ไม่สำเร็จ: %w", err)
	}

	body, err := c.do(req)
	if err != nil {
		return nil, err
	}

	var listed struct {
		RichMenus []MenuSummary `json:"richmenus"`
	}
	if err := json.Unmarshal(body, &listed); err != nil {
		return nil, fmt.Errorf("linerichmenu: อ่านรายการเมนูไม่สำเร็จ: %w", err)
	}
	return listed.RichMenus, nil
}

func (c *Client) Delete(ctx context.Context, richMenuID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete,
		c.apiBase+"/v2/bot/richmenu/"+richMenuID, nil)
	if err != nil {
		return fmt.Errorf("linerichmenu: สร้าง request ไม่สำเร็จ: %w", err)
	}

	_, err = c.do(req)
	return err
}
