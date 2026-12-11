package jobs

import "errors"

var (
	// ErrJobNotFound menandakan lowongan tidak ditemukan di database.
	ErrJobNotFound = errors.New("lowongan tidak ditemukan")

	// ErrFetchInProgress menandakan proses fetch lain sedang berjalan.
	ErrFetchInProgress = errors.New("proses fetch sedang berjalan")
)
