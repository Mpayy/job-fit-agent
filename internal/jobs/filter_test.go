package jobs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFilterReasonByTitle(t *testing.T) {
	senior := FilterReasonSenior

	tests := []struct {
		name  string
		title string
		want  *string
	}{
		{name: "mengandung Senior kapital", title: "Senior Backend Engineer", want: &senior},
		{name: "mengandung senior huruf kecil", title: "senior go developer", want: &senior},
		{name: "mengandung Sr tanpa titik", title: "Sr Backend Engineer", want: &senior},
		{name: "mengandung Sr dengan titik", title: "Sr. Backend Engineer", want: &senior},
		{name: "mengandung Lead", title: "Tech Lead Backend", want: &senior},
		{name: "mengandung lead huruf kecil", title: "lead software engineer", want: &senior},
		{name: "kata Leadership tidak disaring", title: "Engineering Leadership Intern", want: nil},
		{name: "judul backend biasa tidak disaring", title: "Backend Engineer (Go)", want: nil},
		{name: "judul intern tidak disaring", title: "Software Engineer Intern", want: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := FilterReasonByTitle(tc.title)
			assert.Equal(t, tc.want, got)
		})
	}
}
