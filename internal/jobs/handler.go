package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Mpayy/job-fit-agent/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

const maxRequestBodyBytes = 64 * 1024

// JobService mendefinisikan kontrak layanan yang dipanggil oleh Handler jobs.
type JobService interface {
	Fetch(ctx context.Context, maxEmails int) (*FetchResult, error)
	GetByID(ctx context.Context, id int64) (*Job, error)
}

// Handler menangani endpoint HTTP untuk modul jobs.
type Handler struct {
	svc    JobService
	logger *slog.Logger
}

// NewHandler membuat instance Handler untuk modul jobs.
func NewHandler(svc JobService, logger *slog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		logger: logger,
	}
}

// Fetch menangani POST /jobs/fetch untuk mengambil lowongan baru dari Gmail.
func (h *Handler) Fetch(c *gin.Context) {
	maxEmails := defaultMaxEmails

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes)
	var req FetchRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.Error(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "ukuran body melebihi batas 64 KB")
			return
		}
		httpx.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "format body JSON tidak valid")
		return
	}

	if req.MaxEmails != nil {
		if *req.MaxEmails < 1 || *req.MaxEmails > 50 {
			httpx.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "max_emails harus di antara 1 sampai 50")
			return
		}
		maxEmails = *req.MaxEmails
	}

	result, err := h.svc.Fetch(c.Request.Context(), maxEmails)
	if err != nil {
		switch {
		case errors.Is(err, ErrFetchInProgress):
			h.logger.Warn("permintaan fetch ditolak karena proses lain sedang berjalan")
			httpx.Error(c, http.StatusConflict, "FETCH_IN_PROGRESS", "proses fetch lain sedang berjalan")
		case errors.Is(err, ErrGmailAuthRequired):
			h.logger.Error("otorisasi Gmail diperlukan saat fetch", "error", err)
			httpx.Error(c, http.StatusBadGateway, "GMAIL_AUTH_REQUIRED", "otorisasi Gmail diperlukan, jalankan ulang CLI otorisasi")
		case errors.Is(err, ErrGmailUnavailable):
			h.logger.Error("gagal menghubungi Gmail API", "error", err)
			httpx.Error(c, http.StatusBadGateway, "GMAIL_UNAVAILABLE", "layanan Gmail sedang tidak tersedia")
		default:
			h.logger.Error("gagal memproses fetch lowongan", "error", err)
			httpx.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan internal")
		}
		return
	}

	httpx.Success(c, http.StatusOK, result)
}

// List menangani GET /jobs (skeleton).
func (h *Handler) List(c *gin.Context) {
	httpx.Error(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "endpoint belum diimplementasikan")
}

// GetByID menangani GET /jobs/:id.
func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "ID lowongan tidak valid")
		return
	}

	job, err := h.svc.GetByID(c.Request.Context(), id)
	if errors.Is(err, ErrJobNotFound) {
		httpx.Error(c, http.StatusNotFound, "JOB_NOT_FOUND", "lowongan tidak ditemukan")
		return
	}
	if err != nil {
		h.logger.Error("gagal mengambil detail lowongan", "job_id", id, "error", err)
		httpx.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan internal")
		return
	}

	httpx.Success(c, http.StatusOK, job)
}
