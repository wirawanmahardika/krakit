CREATE TABLE refresh_tokens (
  id BIGSERIAL PRIMARY KEY,
  token_hash VARCHAR(64) NOT NULL UNIQUE,
  jti VARCHAR(64) NOT NULL UNIQUE,
  family_id VARCHAR(64) NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  username VARCHAR(100) NOT NULL,
  role VARCHAR(32) NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  replaced_by_jti VARCHAR(64),
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refresh_tokens_family_id ON refresh_tokens (family_id);
CREATE INDEX idx_refresh_tokens_subject ON refresh_tokens (role, user_id);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);
