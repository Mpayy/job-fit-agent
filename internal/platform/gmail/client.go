package gmail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gmailapi "google.golang.org/api/gmail/v1"
)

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

// SaveToken menyimpan token OAuth2 ke disk dengan izin file 0600.
func (c *Client) SaveToken(token *oauth2.Token) error {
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

// ListUnreadAlerts mengambil daftar email alert LinkedIn yang belum dibaca (placeholder untuk tahap implementasi F1).
func (c *Client) ListUnreadAlerts(_ context.Context, _ int) ([]Message, bool, error) {
	return nil, false, ErrAuthRequired
}

// MarkAsRead menandai pesan Gmail sudah dibaca setelah commit DB (placeholder untuk tahap implementasi F1).
func (c *Client) MarkAsRead(_ context.Context, _ string) error {
	return ErrAuthRequired
}
