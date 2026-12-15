package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubJobService struct {
	fetchFn func(ctx context.Context, maxEmails int) (*FetchResult, error)
}

func (s *stubJobService) Fetch(ctx context.Context, maxEmails int) (*FetchResult, error) {
	return s.fetchFn(ctx, maxEmails)
}

func (s *stubJobService) GetByID(_ context.Context, _ int64) (*Job, error) {
	return nil, ErrJobNotFound
}

func TestHandler_Fetch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		body           string
		svcFn          func(ctx context.Context, maxEmails int) (*FetchResult, error)
		wantStatus     int
		wantErrCode    string
		wantMaxEmails  int
	}{
		{
			name:          "tanpa body memakai default max_emails 20",
			body:          "",
			wantMaxEmails: 20,
			svcFn: func(_ context.Context, _ int) (*FetchResult, error) {
				return &FetchResult{
					NewJobs:       []FetchedJob{},
					SkippedEmails: []SkippedEmail{},
					Warnings:      []FetchWarning{},
				}, nil
			},
			wantStatus: http.StatusOK,
		},
		{
			name:          "body valid dengan max_emails 10",
			body:          `{"max_emails": 10}`,
			wantMaxEmails: 10,
			svcFn: func(_ context.Context, _ int) (*FetchResult, error) {
				return &FetchResult{
					NewJobs:       []FetchedJob{},
					SkippedEmails: []SkippedEmail{},
					Warnings:      []FetchWarning{},
				}, nil
			},
			wantStatus: http.StatusOK,
		},
		{
			name:        "max_emails di luar rentang mengembalikan 400 INVALID_REQUEST",
			body:        `{"max_emails": 51}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: "INVALID_REQUEST",
		},
		{
			name:        "json tidak valid mengembalikan 400 INVALID_REQUEST",
			body:        `{invalid`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: "INVALID_REQUEST",
		},
		{
			name: "fetch sedang berjalan mengembalikan 409 FETCH_IN_PROGRESS",
			body: "",
			svcFn: func(_ context.Context, _ int) (*FetchResult, error) {
				return nil, ErrFetchInProgress
			},
			wantStatus:  http.StatusConflict,
			wantErrCode: "FETCH_IN_PROGRESS",
		},
		{
			name: "gmail auth required mengembalikan 502 GMAIL_AUTH_REQUIRED",
			body: "",
			svcFn: func(_ context.Context, _ int) (*FetchResult, error) {
				return nil, ErrGmailAuthRequired
			},
			wantStatus:  http.StatusBadGateway,
			wantErrCode: "GMAIL_AUTH_REQUIRED",
		},
		{
			name: "gmail unavailable mengembalikan 502 GMAIL_UNAVAILABLE",
			body: "",
			svcFn: func(_ context.Context, _ int) (*FetchResult, error) {
				return nil, ErrGmailUnavailable
			},
			wantStatus:  http.StatusBadGateway,
			wantErrCode: "GMAIL_UNAVAILABLE",
		},
		{
			name: "error tak terduga mengembalikan 500 INTERNAL_ERROR",
			body: "",
			svcFn: func(_ context.Context, _ int) (*FetchResult, error) {
				return nil, errors.New("db down")
			},
			wantStatus:  http.StatusInternalServerError,
			wantErrCode: "INTERNAL_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotMaxEmails := 0
			svc := &stubJobService{
				fetchFn: func(ctx context.Context, maxEmails int) (*FetchResult, error) {
					gotMaxEmails = maxEmails
					return tc.svcFn(ctx, maxEmails)
				},
			}

			h := NewHandler(svc, testServiceLogger())
			r := gin.New()
			r.POST("/jobs/fetch", h.Fetch)

			req := httptest.NewRequest(http.MethodPost, "/jobs/fetch", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.wantErrCode != "" {
				var resp struct {
					Error struct {
						Code string `json:"code"`
					} `json:"error"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, tc.wantErrCode, resp.Error.Code)
				return
			}

			assert.Equal(t, tc.wantMaxEmails, gotMaxEmails)
		})
	}
}
