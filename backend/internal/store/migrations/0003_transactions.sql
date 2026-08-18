CREATE TABLE transactions (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    occurred_at       timestamptz NOT NULL,
    amount_satang     bigint NOT NULL CHECK (amount_satang > 0),
    direction         text NOT NULL CHECK (direction IN ('income', 'expense')),
    category_id       uuid REFERENCES categories(id) ON DELETE SET NULL,
    counterparty_name text NOT NULL DEFAULT '',
    note              text NOT NULL DEFAULT '',
    source            text NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'document')),
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

-- หน้าจอหลักคือ "รายการของฉัน เรียงจากใหม่ไปเก่า" จึงทำ index ตามนั้น
CREATE INDEX transactions_user_time_idx ON transactions (user_id, occurred_at DESC);
