package ai

import (
	"context"
	"errors"
	"log/slog"
)

// ErrProviderNotConfigured dikembalikan ketika penyedia AI belum dikonfigurasi.
var ErrProviderNotConfigured = errors.New("penyedia AI belum dikonfigurasi")

// ExtractionResult adalah DTO hasil ekstraksi JD terstruktur dari penyedia AI.
type ExtractionResult struct {
	MinExperienceMonths  *int    `json:"min_experience_months"`
	PrimaryLanguage      *string `json:"primary_language"`
	MinEducation         *string `json:"min_education"`
	RequiresActiveStudent bool   `json:"requires_active_student"`
	Summary              string  `json:"summary"`
	Model                string  `json:"-"`
}

// Client mendefinisikan kontrak adaptor penyedia AI tanpa mengikat ke SDK tertentu.
type Client interface {
	ExtractJD(ctx context.Context, systemPrompt, jdText string) (ExtractionResult, error)
}

// UnimplementedClient adalah implementasi sementara sebelum penyedia AI dipilih.
type UnimplementedClient struct {
	logger *slog.Logger
}

// NewUnimplementedClient membuat stub klien AI sebelum SDK penyedia ditambahkan.
func NewUnimplementedClient(logger *slog.Logger) *UnimplementedClient {
	return &UnimplementedClient{logger: logger}
}

// ExtractJD mengembalikan error bahwa penyedia AI belum dikonfigurasi.
func (c *UnimplementedClient) ExtractJD(_ context.Context, _, _ string) (ExtractionResult, error) {
	c.logger.Warn("pemanggilan AI dipanggil sebelum penyedia dikonfigurasi")
	return ExtractionResult{}, ErrProviderNotConfigured
}
