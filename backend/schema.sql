CREATE TABLE IF NOT EXISTS files (
  id            TEXT PRIMARY KEY,
  drive_type    TEXT NOT NULL CHECK(drive_type IN ('private', 'public', 'music')),
  parent_id     TEXT NULL,
  name          TEXT NOT NULL,
  type          TEXT NOT NULL CHECK(type IN ('file', 'folder')),
  size          INTEGER DEFAULT 0,
  storage_path  TEXT NOT NULL,
  is_deleted    INTEGER DEFAULT 0,
  created_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_files_list ON files(drive_type, parent_id, is_deleted);
