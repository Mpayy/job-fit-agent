package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/Mpayy/job-fit-agent/internal/jobs/parser"
	"github.com/Mpayy/job-fit-agent/internal/platform/gmail"
)

const (
	defaultMaxEmails = 20
	fetchTimeout     = 120 * time.Second
)

// JobRepository mendefinisikan kebutuhan persistensi untuk Service jobs.
type JobRepository interface {
	GetByID(ctx context.Context, id int64) (*Job, error)
	SaveBatch(ctx context.Context, jobs []Job) ([]Job, error)
}

// GmailReader mendefinisikan kontrak pembacaan dan penandaan email Gmail.
type GmailReader interface {
	ListUnreadAlerts(ctx context.Context, maxEmails int) ([]gmail.Message, bool, error)
	MarkAsRead(ctx context.Context, messageID string) error
}

// AlertParser mendefinisikan kontrak parsing HTML email alert lowongan.
type AlertParser interface {
	Parse(htmlBody string) ([]parser.ParsedJob, error)
}

// Service menangani logika bisnis modul jobs.
type Service struct {
	repo    JobRepository
	gmail   GmailReader
	parser  AlertParser
	logger  *slog.Logger
	fetchMu sync.Mutex
}

// NewService membuat instance Service untuk modul jobs.
func NewService(repo JobRepository, gmailReader GmailReader, alertParser AlertParser, logger *slog.Logger) *Service {
	return &Service{
		repo:   repo,
		gmail:  gmailReader,
		parser: alertParser,
		logger: logger,
	}
}

// GetByID mengembalikan detail satu lowongan berdasarkan ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Job, error) {
	return s.repo.GetByID(ctx, id)
}

// Fetch mengambil email alert LinkedIn yang belum dibaca, memparse, menyaring, menyimpan ke DB, lalu menandai sudah dibaca.
func (s *Service) Fetch(ctx context.Context, maxEmails int) (*FetchResult, error) {
	if !s.fetchMu.TryLock() {
		return nil, ErrFetchInProgress
	}
	defer s.fetchMu.Unlock()

	if maxEmails <= 0 {
		maxEmails = defaultMaxEmails
	}

	startedAt := time.Now()
	s.logger.Info("memulai proses fetch lowongan dari Gmail", "max_emails", maxEmails)

	fetchCtx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	messages, hasMore, err := s.gmail.ListUnreadAlerts(fetchCtx, maxEmails)
	if err != nil {
		if errors.Is(err, gmail.ErrAuthRequired) {
			return nil, fmt.Errorf("%w: %v", ErrGmailAuthRequired, err)
		}
		return nil, fmt.Errorf("%w: %v", ErrGmailUnavailable, err)
	}

	result := &FetchResult{
		NewJobs:       []FetchedJob{},
		SkippedEmails: []SkippedEmail{},
		Warnings:      []FetchWarning{},
		HasMore:       hasMore,
	}

	for _, msg := range messages {
		s.logger.Info("memproses email alert",
			"message_id", msg.ID,
			"from", msg.From,
			"subject", msg.Subject,
			"received_at", msg.ReceivedAt.UTC(),
		)

		parsed, parseErr := s.parser.Parse(msg.HTMLBody)
		if parseErr != nil || len(parsed) == 0 {
			result.Summary.EmailsSkipped++
			result.SkippedEmails = append(result.SkippedEmails, SkippedEmail{
				MessageID: msg.ID,
				Reason:    "PARSE_FAILED",
			})
			s.logger.Warn("email dilewati karena gagal diparse dan dibiarkan belum dibaca",
				"message_id", msg.ID,
				"from", msg.From,
				"reason", "PARSE_FAILED",
			)
			continue
		}

		result.Summary.EmailsProcessed++
		result.Summary.JobsFound += len(parsed)

		batch, inEmailDuplicates := buildJobBatch(msg, parsed)
		inserted, err := s.repo.SaveBatch(fetchCtx, batch)
		if err != nil {
			return nil, err
		}

		insertedIDs := make(map[string]struct{}, len(inserted))
		emailNew := 0
		emailFiltered := 0
		for _, job := range inserted {
			insertedIDs[job.LinkedInJobID] = struct{}{}
			if job.FilteredReason != nil {
				result.Summary.JobsFiltered++
				emailFiltered++
				s.logger.Debug("lowongan baru tersimpan dengan status disaring",
					"source_email_id", job.SourceEmailID,
					"from", msg.From,
					"linkedin_job_id", job.LinkedInJobID,
					"title", job.Title,
					"company", job.Company,
					"filtered_reason", *job.FilteredReason,
				)
				continue
			}

			result.Summary.JobsNew++
			emailNew++
			result.NewJobs = append(result.NewJobs, FetchedJob{
				ID:              job.ID,
				LinkedInJobID:   job.LinkedInJobID,
				Title:           job.Title,
				Company:         job.Company,
				Location:        job.Location,
				URL:             job.URL,
				EmailReceivedAt: job.EmailReceivedAt,
			})
			s.logger.Debug("lowongan baru berhasil disimpan",
				"source_email_id", job.SourceEmailID,
				"from", msg.From,
				"job_id", job.ID,
				"linkedin_job_id", job.LinkedInJobID,
				"title", job.Title,
				"company", job.Company,
			)
		}

		for _, candidate := range batch {
			if _, ok := insertedIDs[candidate.LinkedInJobID]; !ok {
				s.logger.Debug("lowongan dilewati karena sudah ada di database",
					"source_email_id", candidate.SourceEmailID,
					"from", msg.From,
					"linkedin_job_id", candidate.LinkedInJobID,
					"title", candidate.Title,
				)
			}
		}

		dbDuplicates := len(batch) - len(inserted)
		result.Summary.JobsDuplicate += inEmailDuplicates + dbDuplicates

		s.logger.Info("ringkasan pemrosesan email selesai",
			"message_id", msg.ID,
			"from", msg.From,
			"jobs_found", len(parsed),
			"jobs_new", emailNew,
			"jobs_filtered", emailFiltered,
			"jobs_duplicate", inEmailDuplicates+dbDuplicates,
		)

		if err := s.gmail.MarkAsRead(fetchCtx, msg.ID); err != nil {
			s.logger.Warn("gagal menandai email sudah dibaca",
				"message_id", msg.ID,
				"from", msg.From,
				"code", "MARK_READ_FAILED",
				"error", err,
			)
			result.Warnings = append(result.Warnings, FetchWarning{
				MessageID: msg.ID,
				Code:      "MARK_READ_FAILED",
			})
		}
	}

	s.logger.Info("proses fetch lowongan selesai",
		"duration_ms", time.Since(startedAt).Milliseconds(),
		"emails_processed", result.Summary.EmailsProcessed,
		"emails_skipped", result.Summary.EmailsSkipped,
		"jobs_found", result.Summary.JobsFound,
		"jobs_new", result.Summary.JobsNew,
		"jobs_filtered", result.Summary.JobsFiltered,
		"jobs_duplicate", result.Summary.JobsDuplicate,
		"has_more", result.HasMore,
	)

	return result, nil
}

func buildJobBatch(msg gmail.Message, parsed []parser.ParsedJob) ([]Job, int) {
	seen := make(map[string]struct{}, len(parsed))
	batch := make([]Job, 0, len(parsed))
	duplicates := 0

	for _, item := range parsed {
		if _, exists := seen[item.LinkedInJobID]; exists {
			duplicates++
			continue
		}
		seen[item.LinkedInJobID] = struct{}{}

		batch = append(batch, Job{
			LinkedInJobID:   item.LinkedInJobID,
			Title:           item.Title,
			Company:         item.Company,
			Location:        item.Location,
			URL:             fmt.Sprintf("https://www.linkedin.com/jobs/view/%s", item.LinkedInJobID),
			SourceEmailID:   msg.ID,
			EmailReceivedAt: msg.ReceivedAt.UTC(),
			FilteredReason:  FilterReasonByTitle(item.Title),
		})
	}

	return batch, duplicates
}
