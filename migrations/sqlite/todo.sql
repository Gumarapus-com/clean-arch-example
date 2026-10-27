CREATE TABLE IF NOT EXISTS todo_list (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    `text` TEXT NOT NULL,
    create_time DATETIME DEFAULT CURRENT_TIMESTAMP,
    done INTEGER DEFAULT 0,
    done_time DATETIME,
    -- done_time only set then done = 1
    CHECK (done_time IS NULL OR done = 1)
);
