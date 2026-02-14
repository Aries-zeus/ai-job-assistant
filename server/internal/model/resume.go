package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Resume 简历模型
type Resume struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID         uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Filename       string         `gorm:"size:255;not null" json:"filename"`
	FilePath       string         `gorm:"size:500;not null" json:"file_path"`
	FileType       string         `gorm:"size:10;not null" json:"file_type"` // pdf/docx/md
	RawText        string         `gorm:"type:text" json:"raw_text"`
	StructuredData datatypes.JSON `gorm:"type:jsonb" json:"structured_data"`
	CreatedAt      time.Time      `json:"created_at"`
}

// BeforeCreate 自动生成 UUID
func (r *Resume) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

// ResumeAnalysis 简历分析结果
type ResumeAnalysis struct {
	ID                  uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ResumeID            uuid.UUID      `gorm:"type:uuid;not null;index" json:"resume_id"`
	ScoreCompleteness   int            `json:"score_completeness"`
	ScoreDepth          int            `json:"score_depth"`
	ScoreQuantification int            `json:"score_quantification"`
	ScoreKeywords       int            `json:"score_keywords"`
	ScoreReadability    int            `json:"score_readability"`
	TotalScore          int            `json:"total_score"`
	Suggestions         datatypes.JSON `gorm:"type:jsonb" json:"suggestions"`
	OptimizedSections   datatypes.JSON `gorm:"type:jsonb" json:"optimized_sections"`
	CreatedAt           time.Time      `json:"created_at"`
}

// BeforeCreate 自动生成 UUID
func (ra *ResumeAnalysis) BeforeCreate(tx *gorm.DB) error {
	if ra.ID == uuid.Nil {
		ra.ID = uuid.New()
	}
	return nil
}
