CREATE TABLE IF NOT EXISTS files (
  id            TEXT PRIMARY KEY,
  drive_type    TEXT NOT NULL CHECK(drive_type IN ('private', 'public', 'music')),
  parent_id     TEXT NULL,
  name          TEXT NOT NULL,
  type          TEXT NOT NULL CHECK(type IN ('file', 'folder')),
  size          INTEGER DEFAULT 0,
  storage_path  TEXT NOT NULL,
  thumbnail     INTEGER NOT NULL DEFAULT 0,
  is_deleted    INTEGER DEFAULT 0,
  created_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_files_list ON files(drive_type, parent_id, is_deleted);

CREATE TABLE IF NOT EXISTS playlists (
  id         TEXT PRIMARY KEY,
  name       TEXT NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS playlist_items (
  playlist_id TEXT NOT NULL,
  file_id     TEXT NOT NULL,
  position    INTEGER NOT NULL DEFAULT 0,
  added_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (playlist_id, file_id)
);
