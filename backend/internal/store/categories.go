package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Category struct {
	ID   uuid.UUID
	Name string
	Kind string
}

// defaultCategories คือหมวดหมู่ที่ผู้ใช้ใหม่ได้ติดตัวไปตอนล็อกอินครั้งแรก
// ผู้ใช้แก้หรือลบทิ้งได้ทั้งหมด เพราะมันเป็นของเขาจริง ๆ ไม่ใช่ของกลางระบบ
var defaultCategories = []Category{
	{Name: "อาหารและเครื่องดื่ม", Kind: "expense"},
	{Name: "เดินทาง", Kind: "expense"},
	{Name: "ที่พักและสาธารณูปโภค", Kind: "expense"},
	{Name: "ช้อปปิ้ง", Kind: "expense"},
	{Name: "สุขภาพ", Kind: "expense"},
	{Name: "บันเทิง", Kind: "expense"},
	{Name: "อื่น ๆ", Kind: "expense"},
	{Name: "เงินเดือน", Kind: "income"},
	{Name: "รายได้เสริม", Kind: "income"},
	{Name: "รายรับอื่น ๆ", Kind: "income"},
}

// SeedDefaultCategories หว่านหมวดหมู่ตั้งต้นให้ผู้ใช้
// เรียกซ้ำได้ไม่พัง เพราะ ON CONFLICT DO NOTHING
func (s *Store) SeedDefaultCategories(ctx context.Context, userID uuid.UUID) error {
	return seedDefaultCategories(ctx, s.db, userID)
}

func seedDefaultCategories(ctx context.Context, db dbConn, userID uuid.UUID) error {
	for _, c := range defaultCategories {
		_, err := db.ExecContext(ctx, `
			INSERT INTO categories (user_id, name, kind)
			VALUES ($1, $2, $3)
			ON CONFLICT (user_id, name, kind) DO NOTHING`,
			userID, c.Name, c.Kind)
		if err != nil {
			return fmt.Errorf("store: หว่านหมวดหมู่ %q ไม่สำเร็จ: %w", c.Name, err)
		}
	}
	return nil
}

func (s *Store) ListCategories(ctx context.Context, userID uuid.UUID) ([]Category, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, kind FROM categories
		WHERE user_id = $1
		ORDER BY kind, name`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: อ่านหมวดหมู่ไม่สำเร็จ: %w", err)
	}
	defer rows.Close()

	categories := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind); err != nil {
			return nil, fmt.Errorf("store: อ่านแถวหมวดหมู่ไม่สำเร็จ: %w", err)
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: อ่านหมวดหมู่ไม่ครบ: %w", err)
	}
	return categories, nil
}

func (s *Store) CreateCategory(ctx context.Context, userID uuid.UUID, name, kind string) (Category, error) {
	c := Category{Name: name, Kind: kind}
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO categories (user_id, name, kind)
		VALUES ($1, $2, $3)
		RETURNING id`, userID, name, kind).Scan(&c.ID)
	if err != nil {
		return Category{}, fmt.Errorf("store: สร้างหมวดหมู่ไม่สำเร็จ: %w", err)
	}
	return c, nil
}
