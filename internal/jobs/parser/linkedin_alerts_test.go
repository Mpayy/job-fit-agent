package parser

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string {
	return &s
}

func TestLinkedInAlertParser_ParseRealFixtures(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	p := NewLinkedInAlertParser(logger)

	t.Run("email jobs-noreply linkedin.html", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("testdata", "linkedin.html"))
		require.NoError(t, err)

		got, err := p.Parse(string(raw))
		require.NoError(t, err)
		require.Len(t, got, 10)

		assert.Equal(t, ParsedJob{
			LinkedInJobID: "4482757990",
			Title:         "Golang Developer",
			Company:       "Bumi Amartha Teknologi Mandiri",
			Location:      strPtr("Jakarta (Di kantor)"),
		}, got[0])

		assert.Equal(t, ParsedJob{
			LinkedInJobID: "4499345064",
			Title:         "Jr Backend Engineer Support",
			Company:       "Ordent",
			Location:      strPtr("Jakarta Raya, Indonesia (Di kantor)"),
		}, got[1])

		// Pastikan link header "Pekerjaan yang serupa dengan ..." dilewati.
		for _, item := range got {
			assert.NotEqual(t, "4497100735", item.LinkedInJobID)
			assert.NotEmpty(t, item.Title)
			assert.NotEmpty(t, item.Company)
		}
	})

	t.Run("email jobalerts-noreply pemberitahuan_pekerjaan_linkedin.html", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("testdata", "pemberitahuan_pekerjaan_linkedin.html"))
		require.NoError(t, err)

		got, err := p.Parse(string(raw))
		require.NoError(t, err)
		require.Equal(t, []ParsedJob{
			{
				LinkedInJobID: "4481569040",
				Title:         "Back End Engineer (Credit) - Sea Labs",
				Company:       "Sea",
				Location:      strPtr("Jakarta Raya, Indonesia"),
			},
			{
				LinkedInJobID: "4397779534",
				Title:         "Back End Engineer (Enterprise Efficiency) - Sea Labs",
				Company:       "Sea",
				Location:      strPtr("Jakarta Raya, Indonesia"),
			},
		}, got)
	})
}

func TestLinkedInAlertParser_ParseErrorsAndFallback(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	p := NewLinkedInAlertParser(logger)

	tests := []struct {
		name    string
		html    string
		want    []ParsedJob
		wantErr bool
	}{
		{
			name: "fallback html sederhana tanpa data-test-id",
			html: `<table><tr><td><a href="https://www.linkedin.com/jobs/view/123456?trackingId=abc">Go Engineer</a><p>PT Contoh · Jakarta</p></td></tr></table>`,
			want: []ParsedJob{
				{
					LinkedInJobID: "123456",
					Title:         "Go Engineer",
					Company:       "PT Contoh",
					Location:      strPtr("Jakarta"),
				},
			},
		},
		{
			name:    "html tanpa lowongan mengembalikan error",
			html:    `<html><body><a href="https://www.linkedin.com/feed/">Feed</a></body></html>`,
			wantErr: true,
		},
		{
			name:    "html kosong mengembalikan error",
			html:    "   ",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := p.Parse(tc.html)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
