package repository

import (
	"context"
	"database/sql"
	"time"
)

type GalleryReviewItem struct {
	ID            string    `json:"id"`
	ParentID      *string   `json:"parent_id"`
	Name          string    `json:"name"`
	Size          int64     `json:"size"`
	FilePath      string    `json:"file_path"`
	ThumbnailPath string    `json:"thumbnail_path"`
	HasThumbnail  bool      `json:"has_thumbnail"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ReviewRepository struct {
	db *sql.DB
}

func NewReviewRepository(db *sql.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) Create(ctx context.Context, item *GalleryReviewItem) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO gallery_review_queue (
			id, parent_id, name, size, file_path, thumbnail_path, has_thumbnail, status, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'pending', datetime('now'), datetime('now'))
	`, item.ID, item.ParentID, item.Name, item.Size, item.FilePath, item.ThumbnailPath, item.HasThumbnail)
	return err
}

func (r *ReviewRepository) ListPending(ctx context.Context) ([]GalleryReviewItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, parent_id, name, size, file_path, thumbnail_path, has_thumbnail, status, created_at, updated_at
		FROM gallery_review_queue
		WHERE status = 'pending'
		ORDER BY created_at DESC, name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]GalleryReviewItem, 0)
	for rows.Next() {
		var item GalleryReviewItem
		if err := rows.Scan(
			&item.ID, &item.ParentID, &item.Name, &item.Size,
			&item.FilePath, &item.ThumbnailPath, &item.HasThumbnail,
			&item.Status, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *ReviewRepository) GetByID(ctx context.Context, id string) (*GalleryReviewItem, error) {
	var item GalleryReviewItem
	err := r.db.QueryRowContext(ctx, `
		SELECT id, parent_id, name, size, file_path, thumbnail_path, has_thumbnail, status, created_at, updated_at
		FROM gallery_review_queue
		WHERE id = ?
	`, id).Scan(
		&item.ID, &item.ParentID, &item.Name, &item.Size,
		&item.FilePath, &item.ThumbnailPath, &item.HasThumbnail,
		&item.Status, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ReviewRepository) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE gallery_review_queue
		SET status = ?, updated_at = datetime('now')
		WHERE id = ?
	`, status, id)
	return err
}

func (r *ReviewRepository) UpdateAfterCrop(ctx context.Context, id, filePath string, size int64, thumbPath string, hasThumb bool) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE gallery_review_queue
		SET file_path = CASE WHEN ? != '' THEN ? ELSE file_path END,
		    size = CASE WHEN ? > 0 THEN ? ELSE size END,
		    thumbnail_path = CASE WHEN ? != '' THEN ? ELSE thumbnail_path END,
		    has_thumbnail = ?,
		    updated_at = datetime('now')
		WHERE id = ? AND status = 'pending'
	`, filePath, filePath, size, size, thumbPath, thumbPath, hasThumb, id)
	return err
}
