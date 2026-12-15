package jobs

import "errors"

var (
	// ErrJobNotFound menandakan lowongan tidak ditemukan di database.
	ErrJobNotFound = errors.New("lowongan tidak ditemukan")

	// ErrFetchInProgress menandakan proses fetch lain sedang berjalan.
	ErrFetchInProgress = errors.New("proses fetch sedang berjalan")

	// ErrGmailAuthRequired menandakan token Gmail tidak berlaku atau perlu otorisasi ulang.
	ErrGmailAuthRequired = errors.New("otorisasi Gmail diperlukan")

	// ErrGmailUnavailable menandakan Gmail API gagal dihubungi atau mengalami gangguan.
	ErrGmailUnavailable = errors.New("layanan Gmail tidak tersedia")
)
