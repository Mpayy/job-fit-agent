package jobs

import "time"

// Job merepresentasikan satu lowongan kerja dari alert LinkedIn.
type Job struct {
	ID              int64     `gorm:"primaryKey;autoIncrement"`
	LinkedInJobID   string    `gorm:"column:linkedin_job_id;uniqueIndex;not null"`
	Title           string    `gorm:"not null"`
	Company         string    `gorm:"not null"`
	Location        *string   `gorm:""`
	URL             string    `gorm:"not null"`
	SourceEmailID   string    `gorm:"column:source_email_id;not null"`
	EmailReceivedAt time.Time `gorm:"column:email_received_at;not null"`
	FilteredReason  *string   `gorm:"column:filtered_reason"`
	CreatedAt       time.Time `gorm:"not null;autoCreateTime"`
}

// TableName menentukan nama tabel PostgreSQL untuk model Job.
func (Job) TableName() string {
	return "jobs"
}

// FetchRequest merepresentasikan body opsional untuk endpoint POST /jobs/fetch.
type FetchRequest struct {
	MaxEmails *int `json:"max_emails"`
}

// FetchedJob merepresentasikan item lowongan baru pada respons POST /jobs/fetch.
type FetchedJob struct {
	ID              int64     `json:"id"`
	LinkedInJobID   string    `json:"linkedin_job_id"`
	Title           string    `json:"title"`
	Company         string    `json:"company"`
	Location        *string   `json:"location"`
	URL             string    `json:"url"`
	EmailReceivedAt time.Time `json:"email_received_at"`
}

// FetchSummary menyimpan ringkasan hitungan proses fetch.
type FetchSummary struct {
	EmailsProcessed int `json:"emails_processed"`
	EmailsSkipped   int `json:"emails_skipped"`
	JobsFound       int `json:"jobs_found"`
	JobsNew         int `json:"jobs_new"`
	JobsFiltered    int `json:"jobs_filtered"`
	JobsDuplicate   int `json:"jobs_duplicate"`
}

// SkippedEmail merepresentasikan email yang gagal diparse dan dibiarkan belum dibaca.
type SkippedEmail struct {
	MessageID string `json:"message_id"`
	Reason    string `json:"reason"`
}

// FetchWarning merepresentasikan peringatan non-fatal setelah data tersimpan.
type FetchWarning struct {
	MessageID string `json:"message_id"`
	Code      string `json:"code"`
}

// FetchResult merepresentasikan payload data respons POST /jobs/fetch.
type FetchResult struct {
	NewJobs       []FetchedJob   `json:"new_jobs"`
	Summary       FetchSummary   `json:"summary"`
	SkippedEmails []SkippedEmail `json:"skipped_emails"`
	Warnings      []FetchWarning `json:"warnings"`
	HasMore       bool           `json:"has_more"`
}
