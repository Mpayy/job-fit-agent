package middleware

import (
	"crypto/subtle"
	"log/slog"
	"net/http"

	"github.com/Mpayy/job-fit-agent/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

const apiKeyHeader = "X-API-Key"

// APIKey memvalidasi header X-API-Key dengan perbandingan waktu-konstan.
func APIKey(expectedKey string, logger *slog.Logger) gin.HandlerFunc {
	expectedBytes := []byte(expectedKey)

	return func(c *gin.Context) {
		provided := c.GetHeader(apiKeyHeader)
		if provided == "" {
			logger.Warn("akses ditolak: header X-API-Key tidak ada", "path", c.Request.URL.Path)
			httpx.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "API key tidak valid atau tidak ditemukan")
			return
		}

		if subtle.ConstantTimeCompare([]byte(provided), expectedBytes) != 1 {
			logger.Warn("akses ditolak: X-API-Key tidak cocok", "path", c.Request.URL.Path)
			httpx.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "API key tidak valid atau tidak ditemukan")
			return
		}

		c.Next()
	}
}
