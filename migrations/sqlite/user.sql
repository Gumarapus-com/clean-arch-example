CREATE TABLE IF NOT EXISTS "user" (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email char(254) UNIQUE NOT NULL,
    password char(255) NOT NULL,
    fullname char(255)
);
CREATE INDEX idx_user_email ON user(email);
