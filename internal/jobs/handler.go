package jobs

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Mpayy/job-fit-agent/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// JobService mendefinisikan kontrak layanan yang dipanggil oleh Handler jobs.
type JobService interface {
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

// Fetch menangani POST /jobs/fetch (skeleton).
func (h *Handler) Fetch(c *gin.Context) {
	httpx.Error(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "endpoint belum diimplementasikan")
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
