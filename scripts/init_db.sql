-- recreate tables
DROP TABLE IF EXISTS balance_transactions;
DROP TABLE IF EXISTS users;

CREATE TABLE users (
  id BIGINT PRIMARY KEY,
  balance_cents BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE balance_transactions (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id),
  amount_cents BIGINT NOT NULL,
  balance_before_cents BIGINT NOT NULL,
  balance_after_cents BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- seed user
INSERT INTO users (id, balance_cents) VALUES (1, 0);
