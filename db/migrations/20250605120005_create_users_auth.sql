-- +goose Up
-- +goose StatementBegin
CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email             TEXT NOT NULL UNIQUE,
    password_hash     TEXT NOT NULL,
    display_name      TEXT NOT NULL,
    avatar_url        TEXT,
    subscription_tier TEXT NOT NULL DEFAULT 'free'
                          CHECK (subscription_tier IN ('free','pro')),
    ads_enabled       BOOLEAN GENERATED ALWAYS AS (subscription_tier = 'free') STORED,
    country_code      CHAR(3) NOT NULL DEFAULT 'BRA',
    email_verified    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_tier  ON users(subscription_tier);

-- Wire owner_id FK on fantasy_teams now that users exists
ALTER TABLE fantasy_teams ADD CONSTRAINT fk_fantasy_teams_owner
    FOREIGN KEY (owner_id) REFERENCES users(id);

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE fantasy_teams DROP CONSTRAINT IF EXISTS fk_fantasy_teams_owner;
DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
DROP INDEX IF EXISTS idx_users_tier;
DROP INDEX IF EXISTS idx_users_email;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
