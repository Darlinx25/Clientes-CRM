ALTER TABLE notes ADD COLUMN billing_status TEXT NOT NULL DEFAULT 'pending';
ALTER TABLE users ADD COLUMN can_manage_note_billing BOOLEAN NOT NULL DEFAULT 0;
