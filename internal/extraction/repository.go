package extraction

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"gorm.io/gorm"
)

// Repository menangani persistensi hasil ekstraksi JD pada PostgreSQL.
type Repository struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewRepository membuat instance Repository untuk modul extraction.
func NewRepository(db *gorm.DB, logger *slog.Logger) *Repository {
	return &Repository{
		db:     db,
		logger: logger,
	}
}

// GetLatestByJobID mengambil hasil ekstraksi terbaru untuk satu lowongan.
func (r *Repository) GetLatestByJobID(ctx context.Context, jobID int64) (*JDExtraction, error) {
	var result JDExtraction
	err := r.db.WithContext(ctx).
		Where("job_id = ?", jobID).
		Order("created_at DESC").
		First(&result).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrExtractionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil ekstraksi terbaru: %w", err)
	}
	return &result, nil
}
