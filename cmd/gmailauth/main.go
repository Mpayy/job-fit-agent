package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mpayy/job-fit-agent/internal/config"
	"github.com/Mpayy/job-fit-agent/internal/platform/gmail"
	"golang.org/x/oauth2"
)

const (
	authWaitTimeout     = 5 * time.Minute
	tokenExchangeTimout = 30 * time.Second
)

type callbackResult struct {
	code string
	err  error
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.LoadGmailConfig()
	if err != nil {
		logger.Error("gagal memuat konfigurasi Gmail", "error", err)
		os.Exit(1)
	}

	client := gmail.NewClient(cfg.CredentialsPath, cfg.TokenPath, "", logger)
	oauthCfg, err := client.LoadOAuthConfig()
	if err != nil {
		logger.Error("gagal memuat konfigurasi OAuth Gmail", "error", err)
		os.Exit(1)
	}

	state, err := generateState()
	if err != nil {
		logger.Error("gagal membuat state OAuth2", "error", err)
		os.Exit(1)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		logger.Error("gagal membuka server callback lokal", "error", err)
		os.Exit(1)
	}

	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		_ = listener.Close()
		logger.Error("alamat listener bukan TCP")
		os.Exit(1)
	}

	oauthCfg.RedirectURL = fmt.Sprintf("http://localhost:%d/callback", tcpAddr.Port)
	authURL := oauthCfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	resultCh := make(chan callbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", newCallbackHandler(state, resultCh))

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			select {
			case resultCh <- callbackResult{err: fmt.Errorf("server callback berhenti tidak terduga: %w", err)}:
			default:
			}
		}
	}()

	logger.Info("buka URL berikut di browser untuk otorisasi Gmail", "url", authURL)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	waitCtx, cancelWait := context.WithTimeout(ctx, authWaitTimeout)
	defer cancelWait()

	var res callbackResult
	select {
	case res = <-resultCh:
	case <-waitCtx.Done():
		res.err = fmt.Errorf("otorisasi dibatalkan atau melewati batas waktu: %w", waitCtx.Err())
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	_ = srv.Shutdown(shutdownCtx)

	if res.err != nil {
		logger.Error("gagal menyelesaikan otorisasi Gmail", "error", res.err)
		os.Exit(1)
	}

	exchangeCtx, cancelExchange := context.WithTimeout(context.Background(), tokenExchangeTimout)
	defer cancelExchange()

	token, err := oauthCfg.Exchange(exchangeCtx, res.code)
	if err != nil {
		logger.Error("gagal menukar authorization code menjadi token", "error", err)
		os.Exit(1)
	}

	if err := client.SaveToken(token); err != nil {
		logger.Error("gagal menyimpan token Gmail", "error", err)
		os.Exit(1)
	}

	logger.Info("token Gmail berhasil disimpan", "token_path", cfg.TokenPath)
}

func newCallbackHandler(expectedState string, resultCh chan<- callbackResult) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if errParam := query.Get("error"); errParam != "" {
			http.Error(w, "Otorisasi Gmail dibatalkan atau gagal.", http.StatusBadRequest)
			sendResult(resultCh, callbackResult{err: fmt.Errorf("otorisasi ditolak oleh penyedia: %s", errParam)})
			return
		}

		gotState := query.Get("state")
		if subtle.ConstantTimeCompare([]byte(gotState), []byte(expectedState)) != 1 {
			http.Error(w, "State OAuth2 tidak valid.", http.StatusBadRequest)
			sendResult(resultCh, callbackResult{err: errors.New("state OAuth2 tidak cocok")})
			return
		}

		code := query.Get("code")
		if code == "" {
			http.Error(w, "Authorization code tidak ditemukan.", http.StatusBadRequest)
			sendResult(resultCh, callbackResult{err: errors.New("authorization code kosong")})
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Otorisasi Gmail berhasil. Silakan tutup tab ini dan kembali ke terminal."))
		sendResult(resultCh, callbackResult{code: code})
	}
}

func sendResult(ch chan<- callbackResult, res callbackResult) {
	select {
	case ch <- res:
	default:
	}
}

func generateState() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
