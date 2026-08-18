package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Category struct {
	ID   uuid.UUID
	Name string
	Kind string
}

// ErrDuplicateCategory คือ sentinel error ที่ CreateCategory คืนเมื่อผู้ใช้คนเดิมมีหมวดหมู่ชื่อนี้
// (kind เดียวกัน) อยู่แล้ว — handler ชั้น httpapi ใช้ errors.Is เพื่อแยกกรณีนี้ (400 ความผิดผู้ใช้)
// ออกจาก error อื่นทั้งหมด (500 ระบบขัดข้อง) เพราะ error จาก driver ก่อนหน้านี้ถูกห่อด้วยข้อความ
// เดียวกันหมดไม่ว่าจะเป็นชื่อซ้ำหรือฐานข้อมูลล่ม ทำให้ client เห็น 400 ทั้งที่ backend พังจริง
var ErrDuplicateCategory = errors.New("store: มีหมวดหมู่ชื่อนี้อยู่แล้ว")

// postgresUniqueViolation คือรหัส error ของ PostgreSQL ตอน insert ชนกับ unique constraint
const postgresUniqueViolation = "23505"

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
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == postgresUniqueViolation {
			return Category{}, fmt.Errorf("%w: %s", ErrDuplicateCategory, name)
		}
		return Category{}, fmt.Errorf("store: สร้างหมวดหมู่ไม่สำเร็จ: %w", err)
	}
	return c, nil
}
