package gmail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

const defaultCallTimeout = 30 * time.Second

// ErrAuthRequired menandakan token Gmail tidak ada, kedaluwarsa, atau dicabut.
var ErrAuthRequired = errors.New("otorisasi Gmail diperlukan")

// Message merepresentasikan ringkasan email mentah yang diambil dari Gmail.
type Message struct {
	ID         string
	HTMLBody   string
	ReceivedAt time.Time
}

// Client membungkus akses Gmail API dengan OAuth2 dan penyimpanan token 0600.
type Client struct {
	credentialsPath string
	tokenPath       string
	alertSender     string
	logger          *slog.Logger
}

// NewClient membuat instance klien Gmail dengan konfigurasi path kredensial dan token.
func NewClient(credentialsPath, tokenPath, alertSender string, logger *slog.Logger) *Client {
	return &Client{
		credentialsPath: credentialsPath,
		tokenPath:       tokenPath,
		alertSender:     alertSender,
		logger:          logger,
	}
}

// LoadOAuthConfig membaca file client secret OAuth2 dengan scope gmail.modify.
func (c *Client) LoadOAuthConfig() (*oauth2.Config, error) {
	raw, err := os.ReadFile(c.credentialsPath)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca file kredensial Gmail: %w", err)
	}

	cfg, err := google.ConfigFromJSON(raw, gmailapi.GmailModifyScope)
	if err != nil {
		return nil, fmt.Errorf("gagal memparse kredensial OAuth2 Gmail: %w", err)
	}

	return cfg, nil
}

// LoadToken membaca token OAuth2 dari disk dan memetakan file tidak valid/hilang ke ErrAuthRequired.
func (c *Client) LoadToken() (*oauth2.Token, error) {
	raw, err := os.ReadFile(c.tokenPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: file token tidak ditemukan", ErrAuthRequired)
		}
		return nil, fmt.Errorf("gagal membaca file token: %w", err)
	}

	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: file token kosong", ErrAuthRequired)
	}

	var tok oauth2.Token
	if err := json.Unmarshal(raw, &tok); err != nil {
		return nil, fmt.Errorf("%w: format token tidak valid", ErrAuthRequired)
	}

	if tok.AccessToken == "" && tok.RefreshToken == "" {
		return nil, fmt.Errorf("%w: token tidak memiliki access token maupun refresh token", ErrAuthRequired)
	}

	return &tok, nil
}

// SaveToken menyimpan token OAuth2 ke disk dengan izin file 0600.
func (c *Client) SaveToken(token *oauth2.Token) error {
	if token == nil {
		return errors.New("token OAuth2 tidak boleh nil")
	}

	if err := os.MkdirAll(filepath.Dir(c.tokenPath), 0o700); err != nil {
		return fmt.Errorf("gagal membuat direktori token: %w", err)
	}

	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal serialisasi token OAuth2: %w", err)
	}

	if err := os.WriteFile(c.tokenPath, data, 0o600); err != nil {
		return fmt.Errorf("gagal menulis file token: %w", err)
	}

	return nil
}

// TokenSource mengembalikan oauth2.TokenSource yang otomatis me-refresh dan menyimpan token ke disk.
func (c *Client) TokenSource(ctx context.Context) (oauth2.TokenSource, error) {
	cfg, err := c.LoadOAuthConfig()
	if err != nil {
		return nil, err
	}

	tok, err := c.LoadToken()
	if err != nil {
		return nil, err
	}

	oauthCtx := context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: defaultCallTimeout})
	base := cfg.TokenSource(oauthCtx, tok)

	return newPersistingTokenSource(base, tok, c.SaveToken), nil
}

// Service membuat klien Gmail API terautentikasi dengan batas waktu panggilan 30 detik.
func (c *Client) Service(ctx context.Context) (*gmailapi.Service, error) {
	ts, err := c.TokenSource(ctx)
	if err != nil {
		return nil, err
	}

	httpClient := oauth2.NewClient(ctx, ts)
	httpClient.Timeout = defaultCallTimeout

	svc, err := gmailapi.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("gagal menginisialisasi layanan Gmail: %w", err)
	}

	return svc, nil
}

// ListUnreadAlerts mengambil daftar email alert LinkedIn yang belum dibaca (placeholder untuk tahap implementasi F1).
func (c *Client) ListUnreadAlerts(_ context.Context, _ int) ([]Message, bool, error) {
	return nil, false, ErrAuthRequired
}

// MarkAsRead menandai pesan Gmail sudah dibaca setelah commit DB (placeholder untuk tahap implementasi F1).
func (c *Client) MarkAsRead(_ context.Context, _ string) error {
	return ErrAuthRequired
}

// persistingTokenSource membungkus oauth2.TokenSource agar setiap token hasil refresh otomatis disimpan ke disk.
type persistingTokenSource struct {
	mu      sync.Mutex
	base    oauth2.TokenSource
	current *oauth2.Token
	saveFn  func(*oauth2.Token) error
}

func newPersistingTokenSource(base oauth2.TokenSource, initial *oauth2.Token, saveFn func(*oauth2.Token) error) *persistingTokenSource {
	return &persistingTokenSource{
		base:    base,
		current: cloneToken(initial),
		saveFn:  saveFn,
	}
}

func (p *persistingTokenSource) Token() (*oauth2.Token, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	tok, err := p.base.Token()
	if err != nil {
		if code, ok := authErrorCode(err); ok {
			return nil, fmt.Errorf("%w: %s", ErrAuthRequired, code)
		}
		return nil, fmt.Errorf("gagal memperbarui token Gmail: %w", err)
	}

	if tok == nil || (tok.AccessToken == "" && tok.RefreshToken == "") {
		return nil, fmt.Errorf("%w: token hasil refresh kosong", ErrAuthRequired)
	}

	if tokenChanged(p.current, tok) {
		if err := p.saveFn(tok); err != nil {
			return nil, err
		}
		p.current = cloneToken(tok)
	}

	return tok, nil
}

func authErrorCode(err error) (string, bool) {
	var retrieveErr *oauth2.RetrieveError
	if !errors.As(err, &retrieveErr) {
		return "", false
	}

	switch retrieveErr.ErrorCode {
	case "invalid_grant", "unauthorized_client", "invalid_client":
		return retrieveErr.ErrorCode, true
	}

	if retrieveErr.Response != nil && (retrieveErr.Response.StatusCode == http.StatusBadRequest || retrieveErr.Response.StatusCode == http.StatusUnauthorized) {
		if retrieveErr.ErrorCode != "" {
			return retrieveErr.ErrorCode, true
		}
		return http.StatusText(retrieveErr.Response.StatusCode), true
	}

	return "", false
}

func tokenChanged(prev, next *oauth2.Token) bool {
	if prev == nil {
		return next != nil
	}
	if next == nil {
		return false
	}
	return prev.AccessToken != next.AccessToken ||
		prev.RefreshToken != next.RefreshToken ||
		!prev.Expiry.Equal(next.Expiry)
}

func cloneToken(tok *oauth2.Token) *oauth2.Token {
	if tok == nil {
		return nil
	}
	cp := *tok
	return &cp
}
