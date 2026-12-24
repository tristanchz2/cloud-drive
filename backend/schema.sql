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

CREATE TABLE IF NOT EXISTS gallery_review_queue (
  id             TEXT PRIMARY KEY,
  parent_id      TEXT NULL,
  name           TEXT NOT NULL,
  size           INTEGER DEFAULT 0,
  file_path      TEXT NOT NULL,
  thumbnail_path TEXT NOT NULL DEFAULT '',
  has_thumbnail  INTEGER NOT NULL DEFAULT 0,
  status         TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'approved', 'rejected')),
  created_at     DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at     DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_gallery_review_status ON gallery_review_queue(status, created_at DESC);
