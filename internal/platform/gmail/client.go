package gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

const defaultCallTimeout = 30 * time.Second

// ErrAuthRequired menandakan token Gmail tidak ada, kedaluwarsa, atau dicabut.
var ErrAuthRequired = errors.New("otorisasi Gmail diperlukan")

// Message merepresentasikan ringkasan email mentah yang diambil dari Gmail.
type Message struct {
	ID         string
	From       string
	Subject    string
	HTMLBody   string
	ReceivedAt time.Time
}

// Client membungkus akses Gmail API dengan OAuth2 dan penyimpanan token 0600.
type Client struct {
	credentialsPath string
	tokenPath       string
	alertSender     string
	logger          *slog.Logger
	serviceFn       func(ctx context.Context) (*gmailapi.Service, error)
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

func (c *Client) getService(ctx context.Context) (*gmailapi.Service, error) {
	if c.serviceFn != nil {
		return c.serviceFn(ctx)
	}
	return c.Service(ctx)
}

func (c *Client) buildAlertQuery() string {
	parts := []string{"label:job-alerts", "is:unread"}
	senders := parseSenders(c.alertSender)
	switch len(senders) {
	case 0:
		// Tidak menambahkan filter from jika konfigurasi kosong.
	case 1:
		parts = append(parts, "from:"+senders[0])
	default:
		fromFilters := make([]string, 0, len(senders))
		for _, s := range senders {
			fromFilters = append(fromFilters, "from:"+s)
		}
		parts = append(parts, "("+strings.Join(fromFilters, " OR ")+")")
	}
	return strings.Join(parts, " ")
}

func parseSenders(raw string) []string {
	var senders []string
	for _, item := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(item); s != "" {
			senders = append(senders, s)
		}
	}
	return senders
}

// ListUnreadAlerts mengambil daftar email alert LinkedIn yang belum dibaca dengan label job-alerts.
func (c *Client) ListUnreadAlerts(ctx context.Context, maxEmails int) ([]Message, bool, error) {
	if maxEmails <= 0 {
		maxEmails = 20
	}

	svc, err := c.getService(ctx)
	if err != nil {
		return nil, false, mapGmailError(err, "gagal menginisialisasi layanan Gmail")
	}

	listCtx, listCancel := context.WithTimeout(ctx, defaultCallTimeout)
	defer listCancel()

	query := c.buildAlertQuery()
	c.logger.Debug("mencari email alert di Gmail", "query", query, "max_emails", maxEmails)

	listResp, err := svc.Users.Messages.List("me").Q(query).MaxResults(int64(maxEmails)).Context(listCtx).Do()
	if err != nil {
		return nil, false, mapGmailError(err, "gagal mengambil daftar email Gmail")
	}

	hasMore := listResp.NextPageToken != ""
	c.logger.Info("daftar email alert ditemukan dari Gmail", "count", len(listResp.Messages), "has_more", hasMore)

	if len(listResp.Messages) == 0 {
		return []Message{}, hasMore, nil
	}

	messages := make([]Message, 0, len(listResp.Messages))
	for _, item := range listResp.Messages {
		msgCtx, msgCancel := context.WithTimeout(ctx, defaultCallTimeout)
		fullMsg, err := svc.Users.Messages.Get("me", item.Id).Format("full").Context(msgCtx).Do()
		msgCancel()
		if err != nil {
			return nil, false, mapGmailError(err, fmt.Sprintf("gagal mengambil detail email %s", item.Id))
		}

		receivedAt := time.Now().UTC()
		if fullMsg.InternalDate > 0 {
			receivedAt = time.UnixMilli(fullMsg.InternalDate).UTC()
		}

		from := extractHeader(fullMsg.Payload, "From")
		subject := extractHeader(fullMsg.Payload, "Subject")
		htmlBody := extractHTMLBody(fullMsg.Payload)

		c.logger.Debug("detail email berhasil diambil dari Gmail",
			"message_id", fullMsg.Id,
			"from", from,
			"subject", subject,
			"has_html", htmlBody != "",
			"received_at", receivedAt,
		)

		messages = append(messages, Message{
			ID:         fullMsg.Id,
			From:       from,
			Subject:    subject,
			HTMLBody:   htmlBody,
			ReceivedAt: receivedAt,
		})
	}

	return messages, hasMore, nil
}

// MarkAsRead menandai pesan Gmail sudah dibaca dengan menghapus label UNREAD setelah commit DB.
func (c *Client) MarkAsRead(ctx context.Context, messageID string) error {
	svc, err := c.getService(ctx)
	if err != nil {
		return mapGmailError(err, "gagal menginisialisasi layanan Gmail")
	}

	callCtx, cancel := context.WithTimeout(ctx, defaultCallTimeout)
	defer cancel()

	req := &gmailapi.ModifyMessageRequest{
		RemoveLabelIds: []string{"UNREAD"},
	}
	if _, err := svc.Users.Messages.Modify("me", messageID, req).Context(callCtx).Do(); err != nil {
		return mapGmailError(err, fmt.Sprintf("gagal menandai email %s sudah dibaca", messageID))
	}

	c.logger.Info("email berhasil ditandai sudah dibaca di Gmail", "message_id", messageID)
	return nil
}

func extractHeader(part *gmailapi.MessagePart, name string) string {
	if part == nil {
		return ""
	}
	for _, h := range part.Headers {
		if strings.EqualFold(h.Name, name) {
			return strings.TrimSpace(h.Value)
		}
	}
	return ""
}

func mapGmailError(err error, msg string) error {
	if errors.Is(err, ErrAuthRequired) {
		return err
	}
	if code, ok := authErrorCode(err); ok {
		return fmt.Errorf("%w: %s", ErrAuthRequired, code)
	}
	var gErr *googleapi.Error
	if errors.As(err, &gErr) && gErr.Code == http.StatusUnauthorized {
		return fmt.Errorf("%w: %s", ErrAuthRequired, gErr.Message)
	}
	if strings.Contains(err.Error(), "invalid_grant") {
		return fmt.Errorf("%w: invalid_grant", ErrAuthRequired)
	}
	return fmt.Errorf("%s: %w", msg, err)
}

func extractHTMLBody(part *gmailapi.MessagePart) string {
	if part == nil {
		return ""
	}

	mime := strings.ToLower(strings.TrimSpace(part.MimeType))
	if (mime == "text/html" || strings.HasPrefix(mime, "text/html;")) && part.Body != nil && part.Body.Data != "" {
		if decoded, err := decodeBase64URL(part.Body.Data); err == nil {
			return decoded
		}
	}

	for _, sub := range part.Parts {
		if html := extractHTMLBody(sub); html != "" {
			return html
		}
	}

	return ""
}

func decodeBase64URL(data string) (string, error) {
	b, err := base64.RawURLEncoding.DecodeString(data)
	if err != nil {
		b, err = base64.URLEncoding.DecodeString(data)
		if err != nil {
			return "", err
		}
	}
	return string(b), nil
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
