package repository

import (
	"context"
	"database/sql"
	"time"
)

type File struct {
	ID          string     `json:"id"`
	DriveType   string     `json:"drive_type"`
	ParentID    *string    `json:"parent_id"`    // 'nil' means root
	Name        string     `json:"name"`
	Type        string     `json:"type"`         // "file" or "folder"
	Size        int64      `json:"size"`
	StoragePath string     `json:"-"`
	IsDeleted   bool       `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(ctx context.Context, f *File) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO files (id, drive_type, parent_id, name, type, size, storage_path, is_deleted, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, datetime('now'), datetime('now'))
	`, f.ID, f.DriveType, f.ParentID, f.Name, f.Type, f.Size, f.StoragePath)
	return err
}

func (r *FileRepository) ListByParent(ctx context.Context, driveType string, parentID *string, limit, offset int) ([]File, error) {
	var rows *sql.Rows
	var err error

	if parentID == nil {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, drive_type, parent_id, name, type, size, storage_path, is_deleted, created_at, updated_at
			FROM files
			WHERE drive_type = ?
			  AND parent_id IS NULL
			  AND is_deleted = 0
			ORDER BY type DESC, name ASC
			LIMIT ? OFFSET ?
		`, driveType, limit, offset)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, drive_type, parent_id, name, type, size, storage_path, is_deleted, created_at, updated_at
			FROM files
			WHERE drive_type = ?
			  AND parent_id = ?
			  AND is_deleted = 0
			ORDER BY type DESC, name ASC
			LIMIT ? OFFSET ?
		`, driveType, *parentID, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]File, 0)
	for rows.Next() {
		var f File
		if err := rows.Scan(&f.ID, &f.DriveType, &f.ParentID, &f.Name, &f.Type, &f.Size, &f.StoragePath, &f.IsDeleted, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func (r *FileRepository) CountByParent(ctx context.Context, driveType string, parentID *string) (int, error) {
	var count int
	var err error

	if parentID == nil {
		err = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM files
			WHERE drive_type = ? AND parent_id IS NULL AND is_deleted = 0
		`, driveType).Scan(&count)
	} else {
		err = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM files
			WHERE drive_type = ? AND parent_id = ? AND is_deleted = 0
		`, driveType, *parentID).Scan(&count)
	}
	return count, err
}

func (r *FileRepository) GetByID(ctx context.Context, id string) (*File, error) {
	var f File
	err := r.db.QueryRowContext(ctx, `
		SELECT id, drive_type, parent_id, name, type, size, storage_path, is_deleted, created_at, updated_at
		FROM files
		WHERE id = ? AND is_deleted = 0
	`, id).Scan(&f.ID, &f.DriveType, &f.ParentID, &f.Name, &f.Type, &f.Size, &f.StoragePath, &f.IsDeleted, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FileRepository) ExistsByName(ctx context.Context, driveType string, parentID *string, name string) (bool, error) {
	var count int
	var err error

	if parentID == nil {
		err = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM files
			WHERE drive_type = ? AND parent_id IS NULL AND name = ? AND is_deleted = 0
		`, driveType, name).Scan(&count)
	} else {
		err = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM files
			WHERE drive_type = ? AND parent_id = ? AND name = ? AND is_deleted = 0
		`, driveType, *parentID, name).Scan(&count)
	}
	return count > 0, err
}

func (r *FileRepository) SoftDelete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE files SET is_deleted = 1, updated_at = datetime('now')
		WHERE id = ?
	`, id)
	return err
}