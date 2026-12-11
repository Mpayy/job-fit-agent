package parser

import (
	"log/slog"
)

// ParsedJob merepresentasikan satu item lowongan hasil parsing HTML email alert LinkedIn.
type ParsedJob struct {
	LinkedInJobID string
	Title         string
	Company       string
	Location      *string
}

// LinkedInAlertParser memparse HTML email notifikasi pekerjaan LinkedIn.
type LinkedInAlertParser struct {
	logger *slog.Logger
}

// NewLinkedInAlertParser membuat instance parser email alert LinkedIn.
func NewLinkedInAlertParser(logger *slog.Logger) *LinkedInAlertParser {
	return &LinkedInAlertParser{logger: logger}
}
