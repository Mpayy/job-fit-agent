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
