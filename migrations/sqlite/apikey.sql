CREATE TABLE IF NOT EXISTS apikey (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    apikey      TEXT    NOT NULL UNIQUE,
    create_time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expire_time TIMESTAMP,
    is_revoked  INTEGER NOT NULL DEFAULT 0 CHECK (is_revoked IN (0, 1)),
    revoke_time TIMESTAMP,
    user_id     INTEGER NOT NULL
);
CREATE INDEX idx_apikey_apikey ON apikey(apikey);
CREATE INDEX idx_apikey_user_id ON apikey(user_id);
