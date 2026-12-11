package extraction

import "errors"

var (
	// ErrExtractionNotFound menandakan lowongan belum memiliki hasil ekstraksi.
	ErrExtractionNotFound = errors.New("hasil ekstraksi tidak ditemukan")

	// ErrJobNotFound menandakan lowongan target ekstraksi tidak ditemukan.
	ErrJobNotFound = errors.New("lowongan tidak ditemukan")

	// ErrJDTooLong menandakan teks JD melebihi batas maksimal 20.000 karakter.
	ErrJDTooLong = errors.New("teks JD melebihi batas maksimal")

	// ErrAIInvalidOutput menandakan keluaran AI tidak sesuai skema JSON.
	ErrAIInvalidOutput = errors.New("keluaran AI tidak valid")
)
