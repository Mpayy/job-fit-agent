package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mpayy/job-fit-agent/internal/config"
	"github.com/Mpayy/job-fit-agent/internal/extraction"
	"github.com/Mpayy/job-fit-agent/internal/jobs"
	"github.com/Mpayy/job-fit-agent/internal/jobs/parser"
	"github.com/Mpayy/job-fit-agent/internal/platform/ai"
	"github.com/Mpayy/job-fit-agent/internal/platform/database"
	"github.com/Mpayy/job-fit-agent/internal/platform/gmail"
	"github.com/Mpayy/job-fit-agent/internal/platform/middleware"
	"github.com/gin-gonic/gin"
)

func parseLogLevel(raw string) slog.Level {
	switch raw {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func main() {
	bootstrapLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		bootstrapLogger.Error("gagal memuat konfigurasi", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLogLevel(cfg.LogLevel),
	}))
	logger.Info("konfigurasi logger aktif", "log_level", parseLogLevel(cfg.LogLevel).String())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.NewPostgres(ctx, cfg.DatabaseURL, logger)
	if err != nil {
		logger.Error("gagal menginisialisasi database", "error", err)
		os.Exit(1)
	}

	gmailClient := gmail.NewClient(cfg.GmailCredentialsPath, cfg.GmailTokenPath, cfg.GmailAlertSender, logger)
	aiClient := ai.NewUnimplementedClient(logger)

	alertParser := parser.NewLinkedInAlertParser(logger)
	jobRepo := jobs.NewRepository(db, logger)
	jobSvc := jobs.NewService(jobRepo, gmailClient, alertParser, logger)
	jobHandler := jobs.NewHandler(jobSvc, logger)

	extRepo := extraction.NewRepository(db, logger)
	extSvc := extraction.NewService(extRepo, jobRepo, aiClient, logger)
	extHandler := extraction.NewHandler(extSvc, logger)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.APIKey(cfg.APIKey, logger))

	router.POST("/jobs/fetch", jobHandler.Fetch)
	router.GET("/jobs", jobHandler.List)
	router.GET("/jobs/:id", jobHandler.GetByID)
	router.POST("/jobs/:id/extraction", extHandler.Create)
	router.GET("/jobs/:id/extraction", extHandler.GetLatest)

	srv := &http.Server{
		Addr:         cfg.Address(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 130 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server API berjalan", "addr", cfg.Address())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server berhenti tidak terduga", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("gagal melakukan shutdown server", "error", err)
		os.Exit(1)
	}

	logger.Info("server berhenti dengan bersih")
}
