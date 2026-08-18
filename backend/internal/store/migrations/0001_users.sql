CREATE TABLE users (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    line_user_id text NOT NULL UNIQUE,
    display_name text NOT NULL DEFAULT '',
    timezone     text NOT NULL DEFAULT 'Asia/Bangkok',
    created_at   timestamptz NOT NULL DEFAULT now()
);
