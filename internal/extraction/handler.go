package extraction

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Mpayy/job-fit-agent/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// ExtractionService mendefinisikan kontrak layanan yang dipanggil oleh Handler extraction.
type ExtractionService interface {
	GetLatest(ctx context.Context, jobID int64) (*JDExtraction, error)
}

// Handler menangani endpoint HTTP untuk modul extraction.
type Handler struct {
	svc    ExtractionService
	logger *slog.Logger
}

// NewHandler membuat instance Handler untuk modul extraction.
func NewHandler(svc ExtractionService, logger *slog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		logger: logger,
	}
}

// Create menangani POST /jobs/:id/extraction (skeleton).
func (h *Handler) Create(c *gin.Context) {
	httpx.Error(c, http.StatusNotImplemented, "NOT_IMPLEMENTED", "endpoint belum diimplementasikan")
}

// GetLatest menangani GET /jobs/:id/extraction.
func (h *Handler) GetLatest(c *gin.Context) {
	jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || jobID <= 0 {
		httpx.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "ID lowongan tidak valid")
		return
	}

	result, err := h.svc.GetLatest(c.Request.Context(), jobID)
	if errors.Is(err, ErrJobNotFound) {
		httpx.Error(c, http.StatusNotFound, "JOB_NOT_FOUND", "lowongan tidak ditemukan")
		return
	}
	if errors.Is(err, ErrExtractionNotFound) {
		httpx.Error(c, http.StatusNotFound, "EXTRACTION_NOT_FOUND", "lowongan belum memiliki hasil ekstraksi")
		return
	}
	if err != nil {
		h.logger.Error("gagal mengambil hasil ekstraksi", "job_id", jobID, "error", err)
		httpx.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "terjadi kesalahan internal")
		return
	}

	httpx.Success(c, http.StatusOK, result)
}
