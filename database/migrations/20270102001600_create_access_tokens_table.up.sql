BEGIN;

CREATE TABLE access_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    refresh_token_id UUID NOT NULL,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_access_tokens_user
        FOREIGN KEY (user_id)
        REFERENCES users(id),

    CONSTRAINT fk_access_tokens_refresh_token
        FOREIGN KEY (refresh_token_id)
        REFERENCES user_sessions(id)
);

CREATE UNIQUE INDEX idx_access_tokens_token_hash
    ON access_tokens(token_hash);

CREATE INDEX idx_access_tokens_refresh_token_id
    ON access_tokens(refresh_token_id);

COMMIT;
