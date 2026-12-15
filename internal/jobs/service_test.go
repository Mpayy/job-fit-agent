package jobs

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Mpayy/job-fit-agent/internal/jobs/parser"
	"github.com/Mpayy/job-fit-agent/internal/platform/gmail"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubJobRepo struct {
	saveBatchFn func(ctx context.Context, jobs []Job) ([]Job, error)
}

func (s *stubJobRepo) GetByID(_ context.Context, _ int64) (*Job, error) {
	return nil, ErrJobNotFound
}

func (s *stubJobRepo) SaveBatch(ctx context.Context, jobs []Job) ([]Job, error) {
	return s.saveBatchFn(ctx, jobs)
}

type stubGmailReader struct {
	listFn     func(ctx context.Context, maxEmails int) ([]gmail.Message, bool, error)
	markReadFn func(ctx context.Context, messageID string) error
	markedIDs  []string
}

func (s *stubGmailReader) ListUnreadAlerts(ctx context.Context, maxEmails int) ([]gmail.Message, bool, error) {
	return s.listFn(ctx, maxEmails)
}

func (s *stubGmailReader) MarkAsRead(ctx context.Context, messageID string) error {
	s.markedIDs = append(s.markedIDs, messageID)
	if s.markReadFn != nil {
		return s.markReadFn(ctx, messageID)
	}
	return nil
}

type stubAlertParser struct {
	parseFn func(htmlBody string) ([]parser.ParsedJob, error)
}

func (s *stubAlertParser) Parse(htmlBody string) ([]parser.ParsedJob, error) {
	return s.parseFn(htmlBody)
}

func testServiceLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestService_Fetch(t *testing.T) {
	now := time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)

	t.Run("sukses fetch dengan filter senior/sr/lead, duplikat, skipped email, dan warning mark read", func(t *testing.T) {
		repo := &stubJobRepo{
			saveBatchFn: func(_ context.Context, jobs []Job) ([]Job, error) {
				// Simulasikan ID 1001 dan 1002 baru tersimpan (1002 kena filter senior), 1003 sudah ada di DB.
				var inserted []Job
				for i, j := range jobs {
					if j.LinkedInJobID == "1003" {
						continue
					}
					j.ID = int64(i + 1)
					inserted = append(inserted, j)
				}
				return inserted, nil
			},
		}

		gmailStub := &stubGmailReader{
			listFn: func(_ context.Context, _ int) ([]gmail.Message, bool, error) {
				return []gmail.Message{
					{ID: "msg-ok", HTMLBody: "ok", ReceivedAt: now},
					{ID: "msg-bad", HTMLBody: "bad", ReceivedAt: now},
				}, true, nil
			},
			markReadFn: func(_ context.Context, messageID string) error {
				if messageID == "msg-ok" {
					return errors.New("mark read timeout")
				}
				return nil
			},
		}

		parserStub := &stubAlertParser{
			parseFn: func(htmlBody string) ([]parser.ParsedJob, error) {
				if htmlBody == "bad" {
					return nil, errors.New("no jobs")
				}
				return []parser.ParsedJob{
					{LinkedInJobID: "1001", Title: "Backend Engineer", Company: "A"},
					{LinkedInJobID: "1001", Title: "Backend Engineer", Company: "A"}, // duplikat dalam email
					{LinkedInJobID: "1002", Title: "Lead Go Developer", Company: "B"},
					{LinkedInJobID: "1003", Title: "Junior Go Developer", Company: "C"}, // duplikat di DB
				}, nil
			},
		}

		svc := NewService(repo, gmailStub, parserStub, testServiceLogger())
		res, err := svc.Fetch(context.Background(), 20)
		require.NoError(t, err)

		assert.True(t, res.HasMore)
		assert.Equal(t, FetchSummary{
			EmailsProcessed: 1,
			EmailsSkipped:   1,
			JobsFound:       4,
			JobsNew:         1,
			JobsFiltered:    1,
			JobsDuplicate:   2,
		}, res.Summary)

		require.Len(t, res.NewJobs, 1)
		assert.Equal(t, "1001", res.NewJobs[0].LinkedInJobID)
		assert.Equal(t, "https://www.linkedin.com/jobs/view/1001", res.NewJobs[0].URL)

		assert.Equal(t, []SkippedEmail{{MessageID: "msg-bad", Reason: "PARSE_FAILED"}}, res.SkippedEmails)
		assert.Equal(t, []FetchWarning{{MessageID: "msg-ok", Code: "MARK_READ_FAILED"}}, res.Warnings)
		// Email yang gagal diparse tidak pernah dipanggil MarkAsRead.
		assert.Equal(t, []string{"msg-ok"}, gmailStub.markedIDs)
	})

	t.Run("gmail auth error dipetakan ke ErrGmailAuthRequired", func(t *testing.T) {
		svc := NewService(
			&stubJobRepo{},
			&stubGmailReader{
				listFn: func(_ context.Context, _ int) ([]gmail.Message, bool, error) {
					return nil, false, gmail.ErrAuthRequired
				},
			},
			&stubAlertParser{},
			testServiceLogger(),
		)

		_, err := svc.Fetch(context.Background(), 20)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrGmailAuthRequired)
	})

	t.Run("fetch bersamaan ditolak dengan ErrFetchInProgress", func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})

		svc := NewService(
			&stubJobRepo{},
			&stubGmailReader{
				listFn: func(_ context.Context, _ int) ([]gmail.Message, bool, error) {
					close(started)
					<-release
					return nil, false, nil
				},
			},
			&stubAlertParser{},
			testServiceLogger(),
		)

		done := make(chan error, 1)
		go func() {
			_, err := svc.Fetch(context.Background(), 20)
			done <- err
		}()

		<-started
		_, errSecond := svc.Fetch(context.Background(), 20)
		assert.ErrorIs(t, errSecond, ErrFetchInProgress)

		close(release)
		require.NoError(t, <-done)
	})
}
