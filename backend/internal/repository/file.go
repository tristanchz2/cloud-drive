package repository

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

type File struct {
	ID          string    `json:"id"`
	DriveType   string    `json:"drive_type"`
	ParentID    *string   `json:"parent_id"` // 'nil' means root
	Name        string    `json:"name"`
	Type        string    `json:"type"` // "file" or "folder"
	Size        int64     `json:"size"`
	FilePath    string    `json:"file_path,omitempty"`
	Thumbnail   bool      `json:"thumbnail,omitempty"`
	StoragePath string    `json:"-"`
	IsDeleted   bool      `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func populateFilePath(f *File) {
	if f.DriveType == "public" && f.Type == "file" && strings.HasPrefix(f.StoragePath, "images/") {
		f.FilePath = f.StoragePath
	}
}

// DeriveThumbnailPath infers the deterministic R2 thumbnail key from images/<uuid>.<ext>.
func DeriveThumbnailPath(storagePath string) string {
	clean := strings.TrimPrefix(strings.TrimSpace(storagePath), "/")
	if !strings.HasPrefix(clean, "images/") {
		return ""
	}
	rel := strings.TrimPrefix(clean, "images/")
	if idx := strings.LastIndex(rel, "."); idx != -1 {
		rel = rel[:idx]
	}
	return "thumbnails/" + rel + ".webp"
}

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(ctx context.Context, f *File) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO files (id, drive_type, parent_id, name, type, size, storage_path, thumbnail, is_deleted, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, datetime('now'), datetime('now'))
	`, f.ID, f.DriveType, f.ParentID, f.Name, f.Type, f.Size, f.StoragePath, f.Thumbnail)
	return err
}

func (r *FileRepository) ListByParent(ctx context.Context, driveType string, parentID *string, limit, offset int) ([]File, error) {
	var rows *sql.Rows
	var err error

	if parentID == nil {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, drive_type, parent_id, name, type, size, storage_path, thumbnail, is_deleted, created_at, updated_at
			FROM files
			WHERE drive_type = ?
			  AND parent_id IS NULL
			  AND is_deleted = 0
			  AND (drive_type != 'public' OR type = 'folder' OR storage_path LIKE 'images/%')
			ORDER BY type DESC, name ASC
			LIMIT ? OFFSET ?
		`, driveType, limit, offset)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, drive_type, parent_id, name, type, size, storage_path, thumbnail, is_deleted, created_at, updated_at
			FROM files
			WHERE drive_type = ?
			  AND parent_id = ?
			  AND is_deleted = 0
			  AND (drive_type != 'public' OR type = 'folder' OR storage_path LIKE 'images/%')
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
		if err := rows.Scan(&f.ID, &f.DriveType, &f.ParentID, &f.Name, &f.Type, &f.Size, &f.StoragePath, &f.Thumbnail, &f.IsDeleted, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		populateFilePath(&f)
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func (r *FileRepository) ListAllFiles(ctx context.Context, driveType string) ([]File, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, drive_type, parent_id, name, type, size, storage_path, thumbnail, is_deleted, created_at, updated_at
		FROM files
		WHERE drive_type = ?
		  AND type = 'file'
		  AND is_deleted = 0
		  AND (drive_type != 'public' OR storage_path LIKE 'images/%')
		ORDER BY created_at DESC, name ASC
	`, driveType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]File, 0)
	for rows.Next() {
		var f File
		if err := rows.Scan(&f.ID, &f.DriveType, &f.ParentID, &f.Name, &f.Type, &f.Size, &f.StoragePath, &f.Thumbnail, &f.IsDeleted, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		populateFilePath(&f)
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
			WHERE drive_type = ?
			  AND parent_id IS NULL
			  AND is_deleted = 0
			  AND (drive_type != 'public' OR type = 'folder' OR storage_path LIKE 'images/%')
		`, driveType).Scan(&count)
	} else {
		err = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM files
			WHERE drive_type = ?
			  AND parent_id = ?
			  AND is_deleted = 0
			  AND (drive_type != 'public' OR type = 'folder' OR storage_path LIKE 'images/%')
		`, driveType, *parentID).Scan(&count)
	}
	return count, err
}

func (r *FileRepository) GetByID(ctx context.Context, id string) (*File, error) {
	var f File
	err := r.db.QueryRowContext(ctx, `
		SELECT id, drive_type, parent_id, name, type, size, storage_path, thumbnail, is_deleted, created_at, updated_at
		FROM files
		WHERE id = ? AND is_deleted = 0
	`, id).Scan(&f.ID, &f.DriveType, &f.ParentID, &f.Name, &f.Type, &f.Size, &f.StoragePath, &f.Thumbnail, &f.IsDeleted, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	populateFilePath(&f)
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

func (r *FileRepository) Rename(ctx context.Context, id, newName string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE files SET name = ?, updated_at = datetime('now')
		WHERE id = ? AND is_deleted = 0
	`, newName, id)
	return err
}

func (r *FileRepository) SoftDelete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE files SET is_deleted = 1, updated_at = datetime('now')
		WHERE id = ?
	`, id)
	return err
}

func (r *FileRepository) SoftDeleteBatch(ctx context.Context, driveType string, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]any, 0, len(ids)+1)
	args = append(args, driveType)
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}

	query := `
		UPDATE files SET is_deleted = 1, updated_at = datetime('now')
		WHERE drive_type = ? AND is_deleted = 0 AND id IN (` + strings.Join(placeholders, ",") + `)
	`
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ListGalleryMissingThumbnails returns all active R2 gallery images where thumbnail = 0.
func (r *FileRepository) ListGalleryMissingThumbnails(ctx context.Context) ([]File, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, drive_type, parent_id, name, type, size, storage_path, thumbnail, is_deleted, created_at, updated_at
		FROM files
		WHERE drive_type = 'public'
		  AND type = 'file'
		  AND is_deleted = 0
		  AND storage_path LIKE 'images/%'
		  AND thumbnail = 0
		ORDER BY created_at DESC, name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]File, 0)
	for rows.Next() {
		var f File
		if err := rows.Scan(&f.ID, &f.DriveType, &f.ParentID, &f.Name, &f.Type, &f.Size, &f.StoragePath, &f.Thumbnail, &f.IsDeleted, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		populateFilePath(&f)
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

// MarkGalleryThumbnails sets thumbnail = 1 for matching gallery image ids and/or R2 file_paths.
func (r *FileRepository) MarkGalleryThumbnails(ctx context.Context, ids []string, filePaths []string) (int64, error) {
	var clauses []string
	var args []any

	if len(ids) > 0 {
		placeholders := make([]string, len(ids))
		for i, id := range ids {
			placeholders[i] = "?"
			args = append(args, id)
		}
		clauses = append(clauses, "id IN ("+strings.Join(placeholders, ",")+")")
	}

	if len(filePaths) > 0 {
		placeholders := make([]string, len(filePaths))
		for i, p := range filePaths {
			placeholders[i] = "?"
			args = append(args, strings.TrimPrefix(strings.TrimSpace(p), "/"))
		}
		clauses = append(clauses, "storage_path IN ("+strings.Join(placeholders, ",")+")")
	}

	if len(clauses) == 0 {
		return 0, nil
	}

	query := `
		UPDATE files
		SET thumbnail = 1, updated_at = datetime('now')
		WHERE drive_type = 'public'
		  AND type = 'file'
		  AND is_deleted = 0
		  AND (` + strings.Join(clauses, " OR ") + `)
	`
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}