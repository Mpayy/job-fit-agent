package main

import (
	"log/slog"
	"os"

	"github.com/Mpayy/job-fit-agent/internal/config"
	"github.com/Mpayy/job-fit-agent/internal/platform/gmail"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("gagal memuat konfigurasi", "error", err)
		os.Exit(1)
	}

	client := gmail.NewClient(cfg.GmailCredentialsPath, cfg.GmailTokenPath, cfg.GmailAlertSender, logger)
	if _, err := client.LoadOAuthConfig(); err != nil {
		logger.Error("gagal memuat konfigurasi OAuth Gmail", "error", err)
		os.Exit(1)
	}

	logger.Info("CLI otorisasi Gmail siap digunakan", "token_path", cfg.GmailTokenPath)
}
