package extraction

import (
	"context"
	"log/slog"

	"github.com/Mpayy/job-fit-agent/internal/platform/ai"
)

// ExtractionRepository mendefinisikan kebutuhan persistensi untuk Service extraction.
type ExtractionRepository interface {
	GetLatestByJobID(ctx context.Context, jobID int64) (*JDExtraction, error)
}

// JobChecker memeriksa keberadaan lowongan lintas modul tanpa membaca tabel modul lain langsung.
type JobChecker interface {
	ExistsByID(ctx context.Context, id int64) (bool, error)
}

// AIClient mendefinisikan kontrak AI yang dibutuhkan oleh modul extraction dengan DTO dari platform/ai.
type AIClient interface {
	ExtractJD(ctx context.Context, systemPrompt, jdText string) (ai.ExtractionResult, error)
}

// Service menangani logika bisnis ekstraksi JD.
type Service struct {
	repo     ExtractionRepository
	jobs     JobChecker
	aiClient AIClient
	logger   *slog.Logger
}

// NewService membuat instance Service untuk modul extraction.
func NewService(repo ExtractionRepository, jobs JobChecker, aiClient AIClient, logger *slog.Logger) *Service {
	return &Service{
		repo:     repo,
		jobs:     jobs,
		aiClient: aiClient,
		logger:   logger,
	}
}

// GetLatest mengambil hasil ekstraksi terbaru untuk satu lowongan.
func (s *Service) GetLatest(ctx context.Context, jobID int64) (*JDExtraction, error) {
	exists, err := s.jobs.ExistsByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrJobNotFound
	}

	return s.repo.GetLatestByJobID(ctx, jobID)
}
