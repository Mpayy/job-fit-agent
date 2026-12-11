package jobs

import (
	"context"
	"log/slog"

	"github.com/Mpayy/job-fit-agent/internal/platform/gmail"
)

// JobRepository mendefinisikan kebutuhan persistensi untuk Service jobs.
type JobRepository interface {
	GetByID(ctx context.Context, id int64) (*Job, error)
}

// GmailReader mendefinisikan kontrak pembacaan dan penandaan email Gmail.
type GmailReader interface {
	ListUnreadAlerts(ctx context.Context, maxEmails int) ([]gmail.Message, bool, error)
	MarkAsRead(ctx context.Context, messageID string) error
}

// Service menangani logika bisnis modul jobs.
type Service struct {
	repo   JobRepository
	gmail  GmailReader
	logger *slog.Logger
}

// NewService membuat instance Service untuk modul jobs.
func NewService(repo JobRepository, gmailReader GmailReader, logger *slog.Logger) *Service {
	return &Service{
		repo:   repo,
		gmail:  gmailReader,
		logger: logger,
	}
}

// GetByID mengembalikan detail satu lowongan berdasarkan ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Job, error) {
	return s.repo.GetByID(ctx, id)
}
