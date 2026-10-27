CREATE TABLE IF NOT EXISTS "user" (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email char(127) UNIQUE,
    password char(255) NOT NULL,
    fullname char(255)
);
CREATE INDEX idx_user_email ON user(email);
