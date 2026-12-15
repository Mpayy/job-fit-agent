package jobs

import "regexp"

// FilterReasonSenior adalah nilai alasan penyaringan untuk judul mengandung "senior", "sr", atau "lead".
const FilterReasonSenior = "senior"

var seniorTitleRegex = regexp.MustCompile(`(?i)\b(senior|sr|lead)\b`)

// FilterReasonByTitle memeriksa apakah judul lowongan termasuk kategori yang harus disaring.
// Mengembalikan alasan penyaringan ("senior") atau nil jika lolos.
func FilterReasonByTitle(title string) *string {
	if seniorTitleRegex.MatchString(title) {
		reason := FilterReasonSenior
		return &reason
	}
	return nil
}
