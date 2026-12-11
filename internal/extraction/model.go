package extraction

import "time"

// JDExtraction merepresentasikan hasil ekstraksi terstruktur atas satu teks JD.
type JDExtraction struct {
	ID                    int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	JobID                 int64     `gorm:"column:job_id;index;not null" json:"job_id"`
	JDText                string    `gorm:"column:jd_text;not null" json:"-"`
	MinExperienceMonths   *int      `gorm:"column:min_experience_months" json:"min_experience_months"`
	PrimaryLanguage       *string   `gorm:"column:primary_language" json:"primary_language"`
	MinEducation          *string   `gorm:"column:min_education" json:"min_education"`
	RequiresActiveStudent bool      `gorm:"column:requires_active_student;not null;default:false" json:"requires_active_student"`
	Summary               string    `gorm:"not null" json:"summary"`
	Model                 string    `gorm:"not null" json:"model"`
	CreatedAt             time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
}

// TableName menentukan nama tabel PostgreSQL untuk model JDExtraction.
func (JDExtraction) TableName() string {
	return "jd_extractions"
}
