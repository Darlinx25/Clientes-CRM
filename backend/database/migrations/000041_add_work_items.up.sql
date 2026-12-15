CREATE TABLE IF NOT EXISTS work_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    user_id INTEGER NOT NULL,
    contact_id INTEGER NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL,
    date DATETIME NOT NULL,
    billing_status TEXT NOT NULL DEFAULT 'pending',
    author_id INTEGER NOT NULL DEFAULT 0,
    edited_by_id INTEGER NOT NULL DEFAULT 0,
    original_title TEXT,
    original_content TEXT,
    CONSTRAINT fk_work_items_contact FOREIGN KEY (contact_id) REFERENCES contacts(id) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_work_items_user_id ON work_items(user_id);
CREATE INDEX IF NOT EXISTS idx_work_items_contact_id ON work_items(contact_id);
CREATE INDEX IF NOT EXISTS idx_work_items_date ON work_items(date);
CREATE INDEX IF NOT EXISTS idx_work_items_deleted_at ON work_items(deleted_at);
