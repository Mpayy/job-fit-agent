package gmail

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	gmailapi "google.golang.org/api/gmail/v1"
)

type stubTokenSource struct {
	tok *oauth2.Token
	err error
}

func (s *stubTokenSource) Token() (*oauth2.Token, error) {
	return s.tok, s.err
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestClient_SaveAndLoadToken(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T, client *Client, tokenPath string)
		wantErrIs error
		wantToken *oauth2.Token
	}{
		{
			name: "simpan dan baca token valid dengan izin 0600",
			setup: func(t *testing.T, client *Client, _ string) {
				tok := &oauth2.Token{
					AccessToken:  "access-123",
					RefreshToken: "refresh-456",
					TokenType:    "Bearer",
					Expiry:       time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC),
				}
				require.NoError(t, client.SaveToken(tok))
			},
			wantToken: &oauth2.Token{
				AccessToken:  "access-123",
				RefreshToken: "refresh-456",
				TokenType:    "Bearer",
				Expiry:       time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC),
			},
		},
		{
			name:      "file token tidak ada",
			setup:     func(_ *testing.T, _ *Client, _ string) {},
			wantErrIs: ErrAuthRequired,
		},
		{
			name: "file token kosong",
			setup: func(t *testing.T, _ *Client, tokenPath string) {
				require.NoError(t, os.WriteFile(tokenPath, []byte("   \n"), 0o600))
			},
			wantErrIs: ErrAuthRequired,
		},
		{
			name: "file token bukan JSON valid",
			setup: func(t *testing.T, _ *Client, tokenPath string) {
				require.NoError(t, os.WriteFile(tokenPath, []byte("{bukan-json"), 0o600))
			},
			wantErrIs: ErrAuthRequired,
		},
		{
			name: "file token tanpa access token dan refresh token",
			setup: func(t *testing.T, _ *Client, tokenPath string) {
				require.NoError(t, os.WriteFile(tokenPath, []byte(`{"token_type":"Bearer"}`), 0o600))
			},
			wantErrIs: ErrAuthRequired,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tokenPath := filepath.Join(dir, "nested", "token.json")
			require.NoError(t, os.MkdirAll(filepath.Dir(tokenPath), 0o700))

			client := NewClient(filepath.Join(dir, "credentials.json"), tokenPath, "", testLogger())
			tc.setup(t, client, tokenPath)

			got, err := client.LoadToken()
			if tc.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErrIs)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantToken.AccessToken, got.AccessToken)
			assert.Equal(t, tc.wantToken.RefreshToken, got.RefreshToken)
			assert.True(t, tc.wantToken.Expiry.Equal(got.Expiry))

			info, statErr := os.Stat(tokenPath)
			require.NoError(t, statErr)
			assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		})
	}
}

func TestClient_LoadOAuthConfig(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		writeFile bool
		wantErr   bool
	}{
		{
			name:      "kredensial valid",
			writeFile: true,
			content:   `{"installed":{"client_id":"cid","project_id":"pid","auth_uri":"https://accounts.google.com/o/oauth2/auth","token_uri":"https://oauth2.googleapis.com/token","client_secret":"secret","redirect_uris":["http://localhost"]}}`,
			wantErr:   false,
		},
		{
			name:      "file tidak ditemukan",
			writeFile: false,
			wantErr:   true,
		},
		{
			name:      "json tidak valid",
			writeFile: true,
			content:   `{rusak`,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			credPath := filepath.Join(dir, "credentials.json")
			if tc.writeFile {
				require.NoError(t, os.WriteFile(credPath, []byte(tc.content), 0o600))
			}

			client := NewClient(credPath, filepath.Join(dir, "token.json"), "", testLogger())
			cfg, err := client.LoadOAuthConfig()
			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, []string{gmailapi.GmailModifyScope}, cfg.Scopes)
		})
	}
}

func TestPersistingTokenSource(t *testing.T) {
	initialExpiry := time.Date(2026, 12, 11, 16, 0, 0, 0, time.UTC)
	refreshedExpiry := time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		initial      *oauth2.Token
		base         oauth2.TokenSource
		wantSaveCnt  int
		wantErrIs    error
		wantErr      bool
		wantAccess   string
	}{
		{
			name: "token tidak berubah tidak menulis ulang",
			initial: &oauth2.Token{
				AccessToken:  "access-1",
				RefreshToken: "refresh-1",
				Expiry:       initialExpiry,
			},
			base: &stubTokenSource{
				tok: &oauth2.Token{
					AccessToken:  "access-1",
					RefreshToken: "refresh-1",
					Expiry:       initialExpiry,
				},
			},
			wantSaveCnt: 0,
			wantAccess:  "access-1",
		},
		{
			name: "token di-refresh menulis ulang ke disk",
			initial: &oauth2.Token{
				AccessToken:  "access-1",
				RefreshToken: "refresh-1",
				Expiry:       initialExpiry,
			},
			base: &stubTokenSource{
				tok: &oauth2.Token{
					AccessToken:  "access-2",
					RefreshToken: "refresh-1",
					Expiry:       refreshedExpiry,
				},
			},
			wantSaveCnt: 1,
			wantAccess:  "access-2",
		},
		{
			name: "error invalid_grant dipetakan ke ErrAuthRequired",
			initial: &oauth2.Token{
				AccessToken:  "access-1",
				RefreshToken: "refresh-1",
				Expiry:       initialExpiry,
			},
			base: &stubTokenSource{
				err: &oauth2.RetrieveError{
					Response:  &http.Response{StatusCode: http.StatusBadRequest},
					ErrorCode: "invalid_grant",
				},
			},
			wantSaveCnt: 0,
			wantErrIs:   ErrAuthRequired,
			wantErr:     true,
		},
		{
			name: "error jaringan biasa tidak dipetakan ke ErrAuthRequired",
			initial: &oauth2.Token{
				AccessToken:  "access-1",
				RefreshToken: "refresh-1",
				Expiry:       initialExpiry,
			},
			base: &stubTokenSource{
				err: errors.New("connection reset"),
			},
			wantSaveCnt: 0,
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saveCount := 0
			var savedTok *oauth2.Token
			ts := newPersistingTokenSource(tc.base, tc.initial, func(tok *oauth2.Token) error {
				saveCount++
				savedTok = tok
				return nil
			})

			got, err := ts.Token()
			assert.Equal(t, tc.wantSaveCnt, saveCount)

			if tc.wantErr {
				require.Error(t, err)
				if tc.wantErrIs != nil {
					assert.ErrorIs(t, err, tc.wantErrIs)
				} else {
					assert.NotErrorIs(t, err, ErrAuthRequired)
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantAccess, got.AccessToken)
			if tc.wantSaveCnt > 0 {
				require.NotNil(t, savedTok)
				assert.Equal(t, tc.wantAccess, savedTok.AccessToken)
			}
		})
	}
}

func TestClient_TokenSource_AutoRefreshPersistsToFile(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		respBody   map[string]any
		wantErrIs  error
		wantAccess string
	}{
		{
			name:       "refresh berhasil memperbarui token.json",
			statusCode: http.StatusOK,
			respBody: map[string]any{
				"access_token": "new-access-token",
				"token_type":   "Bearer",
				"expires_in":   3600,
			},
			wantAccess: "new-access-token",
		},
		{
			name:       "refresh gagal invalid_grant menghasilkan ErrAuthRequired",
			statusCode: http.StatusBadRequest,
			respBody: map[string]any{
				"error":             "invalid_grant",
				"error_description": "Token has been expired or revoked.",
			},
			wantErrIs: ErrAuthRequired,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.statusCode)
				_ = json.NewEncoder(w).Encode(tc.respBody)
			}))
			defer srv.Close()

			dir := t.TempDir()
			credPath := filepath.Join(dir, "credentials.json")
			tokenPath := filepath.Join(dir, "token.json")

			credData := map[string]any{
				"installed": map[string]any{
					"client_id":     "cid",
					"project_id":    "pid",
					"auth_uri":      "https://accounts.google.com/o/oauth2/auth",
					"token_uri":     srv.URL,
					"client_secret": "secret",
					"redirect_uris": []string{"http://localhost"},
				},
			}
			rawCred, err := json.Marshal(credData)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(credPath, rawCred, 0o600))

			client := NewClient(credPath, tokenPath, "", testLogger())
			expiredToken := &oauth2.Token{
				AccessToken:  "old-access-token",
				RefreshToken: "valid-refresh-token",
				TokenType:    "Bearer",
				Expiry:       time.Now().Add(-1 * time.Hour),
			}
			require.NoError(t, client.SaveToken(expiredToken))

			ts, err := client.TokenSource(context.Background())
			require.NoError(t, err)

			got, err := ts.Token()
			if tc.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErrIs)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantAccess, got.AccessToken)

			reloaded, err := client.LoadToken()
			require.NoError(t, err)
			assert.Equal(t, tc.wantAccess, reloaded.AccessToken)
			assert.Equal(t, "valid-refresh-token", reloaded.RefreshToken)
		})
	}
}
