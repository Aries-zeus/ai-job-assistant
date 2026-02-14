package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// InterviewSession 面试会话
type InterviewSession struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	ResumeID       uuid.UUID  `gorm:"type:uuid;not null" json:"resume_id"`
	Mode           string     `gorm:"size:50;not null" json:"mode"`                  // resume_drill/baguwen/scenario/comprehensive
	Status         string     `gorm:"size:20;not null;default:active" json:"status"` // active/completed/cancelled
	TargetCompany  string     `gorm:"size:100" json:"target_company"`
	TargetPosition string     `gorm:"size:100" json:"target_position"`
	QuestionCount  int        `gorm:"default:0" json:"question_count"`
	StartedAt      time.Time  `json:"started_at"`
	EndedAt        *time.Time `json:"ended_at,omitempty"`
}

// BeforeCreate 自动生成 UUID 和开始时间
func (s *InterviewSession) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.StartedAt.IsZero() {
		s.StartedAt = time.Now()
	}
	return nil
}

// InterviewMessage 面试消息
type InterviewMessage struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	SessionID uuid.UUID      `gorm:"type:uuid;not null;index" json:"session_id"`
	Role      string         `gorm:"size:20;not null" json:"role"` // interviewer/candidate
	Content   string         `gorm:"type:text;not null" json:"content"`
	Feedback  datatypes.JSON `gorm:"type:jsonb" json:"feedback,omitempty"`
	Sequence  int            `gorm:"not null" json:"sequence"`
	CreatedAt time.Time      `json:"created_at"`
}

// BeforeCreate 自动生成 UUID
func (m *InterviewMessage) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

// InterviewReport 面试报告
type InterviewReport struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	SessionID       uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex" json:"session_id"`
	OverallRating   string         `gorm:"size:5" json:"overall_rating"` // A/B/C/D/E
	OverallScore    int            `json:"overall_score"`
	DomainScores    datatypes.JSON `gorm:"type:jsonb" json:"domain_scores"`
	Weaknesses      datatypes.JSON `gorm:"type:jsonb" json:"weaknesses"`
	Strengths       datatypes.JSON `gorm:"type:jsonb" json:"strengths"`
	Recommendations datatypes.JSON `gorm:"type:jsonb" json:"recommendations"`
	Summary         string         `gorm:"type:text" json:"summary"`
	CreatedAt       time.Time      `json:"created_at"`
}

// BeforeCreate 自动生成 UUID
func (r *InterviewReport) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
