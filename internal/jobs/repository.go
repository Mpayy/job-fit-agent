package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"gorm.io/gorm"
)

// Repository menangani persistensi data lowongan pada PostgreSQL.
type Repository struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewRepository membuat instance Repository untuk modul jobs.
func NewRepository(db *gorm.DB, logger *slog.Logger) *Repository {
	return &Repository{
		db:     db,
		logger: logger,
	}
}

// ExistsByID memeriksa apakah lowongan dengan ID internal tersebut ada di database.
func (r *Repository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Job{}).Where("id = ?", id).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("gagal memeriksa keberadaan lowongan: %w", err)
	}
	return count > 0, nil
}

// GetByID mengambil satu lowongan berdasarkan ID internalnya.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Job, error) {
	var job Job
	err := r.db.WithContext(ctx).First(&job, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrJobNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil lowongan: %w", err)
	}
	return &job, nil
}
