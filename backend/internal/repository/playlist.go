package repository

import (
	"context"
	"database/sql"
	"time"
)

type Playlist struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	TrackCount int       `json:"track_count"`
	CreatedAt  time.Time `json:"created_at"`
}

type PlaylistRepository struct {
	db *sql.DB
}

func NewPlaylistRepository(db *sql.DB) *PlaylistRepository {
	return &PlaylistRepository{db: db}
}

func (r *PlaylistRepository) Create(ctx context.Context, id, name string) (*Playlist, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO playlists (id, name, created_at)
		VALUES (?, ?, datetime('now'))
	`, id, name)
	if err != nil {
		return nil, err
	}

	var p Playlist
	err = r.db.QueryRowContext(ctx, `
		SELECT id, name, 0, created_at FROM playlists WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.TrackCount, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlaylistRepository) List(ctx context.Context) ([]Playlist, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.name, COUNT(f.id) AS track_count, p.created_at
		FROM playlists p
		LEFT JOIN playlist_items pi ON pi.playlist_id = p.id
		LEFT JOIN files f ON f.id = pi.file_id AND f.drive_type = 'music' AND f.is_deleted = 0
		GROUP BY p.id, p.name, p.created_at
		ORDER BY p.created_at DESC, p.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	playlists := make([]Playlist, 0)
	for rows.Next() {
		var p Playlist
		if err := rows.Scan(&p.ID, &p.Name, &p.TrackCount, &p.CreatedAt); err != nil {
			return nil, err
		}
		playlists = append(playlists, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return playlists, nil
}

func (r *PlaylistRepository) Rename(ctx context.Context, id, newName string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE playlists SET name = ? WHERE id = ?
	`, newName, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PlaylistRepository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM playlist_items WHERE playlist_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM playlists WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PlaylistRepository) ListTracks(ctx context.Context, playlistID string) ([]File, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT f.id, f.drive_type, f.parent_id, f.name, f.type, f.size, f.storage_path, f.is_deleted, f.created_at, f.updated_at
		FROM playlist_items pi
		JOIN files f ON f.id = pi.file_id
		WHERE pi.playlist_id = ?
		  AND f.drive_type = 'music'
		  AND f.is_deleted = 0
		ORDER BY pi.position ASC, pi.added_at ASC
	`, playlistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tracks := make([]File, 0)
	for rows.Next() {
		var f File
		if err := rows.Scan(&f.ID, &f.DriveType, &f.ParentID, &f.Name, &f.Type, &f.Size, &f.StoragePath, &f.IsDeleted, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		tracks = append(tracks, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tracks, nil
}

func (r *PlaylistRepository) AddTracks(ctx context.Context, playlistID string, fileIDs []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM playlists WHERE id = ?`, playlistID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return sql.ErrNoRows
	}

	var maxPos int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) FROM playlist_items WHERE playlist_id = ?`, playlistID).Scan(&maxPos); err != nil {
		return err
	}

	for _, fileID := range fileIDs {
		maxPos++
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO playlist_items (playlist_id, file_id, position, added_at)
			SELECT ?, id, ?, datetime('now')
			FROM files
			WHERE id = ? AND drive_type = 'music' AND is_deleted = 0
		`, playlistID, maxPos, fileID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PlaylistRepository) RemoveTracks(ctx context.Context, playlistID string, fileIDs []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, fileID := range fileIDs {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM playlist_items WHERE playlist_id = ? AND file_id = ?
		`, playlistID, fileID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
