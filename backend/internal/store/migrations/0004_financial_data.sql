CREATE TABLE accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    kind text NOT NULL CHECK (kind IN ('cash', 'bank', 'stocks', 'funds', 'gold', 'other', 'debt')),
    balance_satang bigint NOT NULL CHECK (balance_satang >= 0 AND balance_satang <= 9007199254740991),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX accounts_user_idx ON accounts (user_id);

ALTER TABLE transactions DROP CONSTRAINT transactions_direction_check;
ALTER TABLE transactions ADD CONSTRAINT transactions_direction_check
    CHECK (direction IN ('income', 'expense', 'transfer'));
ALTER TABLE transactions ADD COLUMN account_id uuid;
ALTER TABLE transactions ADD COLUMN to_account_id uuid;
ALTER TABLE transactions ADD CONSTRAINT transactions_account_fk
    FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE RESTRICT;
ALTER TABLE transactions ADD CONSTRAINT transactions_to_account_fk
    FOREIGN KEY (to_account_id) REFERENCES accounts(id) ON DELETE RESTRICT;

CREATE TABLE financial_events (
    id bigserial PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    recorded_at timestamptz NOT NULL,
    net_worth_delta numeric(40, 0) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX financial_events_user_recorded_idx ON financial_events (user_id, recorded_at);

CREATE TABLE user_settings (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    hide_balances boolean NOT NULL DEFAULT false,
    show_decimals boolean NOT NULL DEFAULT true,
    goal_satang bigint NOT NULL DEFAULT 0 CHECK (goal_satang BETWEEN 0 AND 9007199254740991),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE category_rules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    counterparty_key text NOT NULL,
    counterparty_name text NOT NULL CHECK (char_length(counterparty_name) BETWEEN 1 AND 80),
    direction text NOT NULL CHECK (direction IN ('income', 'expense')),
    category_id uuid NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, counterparty_key, direction)
);
CREATE INDEX category_rules_user_idx ON category_rules (user_id);
