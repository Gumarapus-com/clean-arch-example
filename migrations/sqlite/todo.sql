CREATE TABLE IF NOT EXISTS todo_list (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    `text` TEXT NOT NULL,
    create_time DATETIME DEFAULT CURRENT_TIMESTAMP,
    done INTEGER NOT NULL DEFAULT 0 CHECK (done IN (0, 1)),
    done_time DATETIME,
    user_id INTEGER NOT NULL,
    FOREIGN KEY (user_id) REFERENCES user(id),
    -- done_time only set then done = 1
    CHECK (done_time IS NULL OR done = 1)
);
