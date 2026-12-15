package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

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

// SaveBatch menyimpan batch lowongan dari satu email secara atomik dalam satu transaksi.
// Baris yang linkedin_job_id-nya sudah ada diabaikan (idempoten) dan hanya baris baru yang dikembalikan.
func (r *Repository) SaveBatch(ctx context.Context, jobs []Job) ([]Job, error) {
	if len(jobs) == 0 {
		return []Job{}, nil
	}

	var inserted []Job
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		placeholders := make([]string, 0, len(jobs))
		args := make([]any, 0, len(jobs)*8)
		for _, j := range jobs {
			placeholders = append(placeholders, "(?, ?, ?, ?, ?, ?, ?, ?)")
			args = append(args,
				j.LinkedInJobID,
				j.Title,
				j.Company,
				j.Location,
				j.URL,
				j.SourceEmailID,
				j.EmailReceivedAt.UTC(),
				j.FilteredReason,
			)
		}

		query := fmt.Sprintf(`
			INSERT INTO jobs (
				linkedin_job_id,
				title,
				company,
				location,
				url,
				source_email_id,
				email_received_at,
				filtered_reason
			)
			VALUES %s
			ON CONFLICT (linkedin_job_id) DO NOTHING
			RETURNING id, linkedin_job_id, title, company, location, url, source_email_id, email_received_at, filtered_reason, created_at
		`, strings.Join(placeholders, ", "))

		if err := tx.Raw(query, args...).Scan(&inserted).Error; err != nil {
			return fmt.Errorf("gagal menyimpan batch lowongan: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if r.logger != nil {
		r.logger.Debug("batch lowongan disimpan ke database",
			"source_email_id", jobs[0].SourceEmailID,
			"attempted", len(jobs),
			"inserted", len(inserted),
		)
	}

	return inserted, nil
}
