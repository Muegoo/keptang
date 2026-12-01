ALTER TABLE user_settings
    ADD COLUMN monthly_budget_satang bigint NOT NULL DEFAULT 0
    CHECK (monthly_budget_satang BETWEEN 0 AND 9007199254740991);

CREATE TABLE pockets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    icon text NOT NULL DEFAULT 'shield',
    color text NOT NULL DEFAULT 'blue',
    saved_satang bigint NOT NULL DEFAULT 0 CHECK (saved_satang BETWEEN 0 AND 9007199254740991),
    target_satang bigint NOT NULL CHECK (target_satang BETWEEN 1 AND 9007199254740991),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX pockets_user_idx ON pockets (user_id, created_at);
