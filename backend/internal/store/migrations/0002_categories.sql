-- user_id เป็น NOT NULL เสมอ ไม่มีหมวดหมู่กลางของระบบ
-- หมวดหมู่ตั้งต้นถูกหว่านให้ผู้ใช้แต่ละคนตอนล็อกอินครั้งแรก
-- เพื่อให้กฎ "ทุก query กรองด้วย user_id" ไม่มีข้อยกเว้นเลย
CREATE TABLE categories (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name       text NOT NULL,
    kind       text NOT NULL CHECK (kind IN ('income', 'expense')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, name, kind)
);

CREATE INDEX categories_user_idx ON categories (user_id);
