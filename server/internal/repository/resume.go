package repository

import (
	"github.com/agent/server/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ResumeRepo 简历数据访问层
type ResumeRepo struct {
	db *gorm.DB
}

// NewResumeRepo 创建简历数据访问层
func NewResumeRepo(db *gorm.DB) *ResumeRepo {
	return &ResumeRepo{db: db}
}

// Create 创建简历记录
func (r *ResumeRepo) Create(resume *model.Resume) error {
	return r.db.Create(resume).Error
}

// GetByID 根据 ID 获取简历
func (r *ResumeRepo) GetByID(id uuid.UUID) (*model.Resume, error) {
	var resume model.Resume
	if err := r.db.First(&resume, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &resume, nil
}

// List 获取简历列表（按创建时间倒序）
func (r *ResumeRepo) List(userID uuid.UUID) ([]model.Resume, error) {
	var resumes []model.Resume
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&resumes).Error
	return resumes, err
}

// SaveAnalysis 保存分析结果
func (r *ResumeRepo) SaveAnalysis(analysis *model.ResumeAnalysis) error {
	return r.db.Create(analysis).Error
}

// GetAnalysis 获取简历最新分析结果
func (r *ResumeRepo) GetAnalysis(resumeID uuid.UUID) (*model.ResumeAnalysis, error) {
	var analysis model.ResumeAnalysis
	err := r.db.Where("resume_id = ?", resumeID).Order("created_at DESC").First(&analysis).Error
	if err != nil {
		return nil, err
	}
	return &analysis, nil
}

// AutoMigrate 自动迁移所有模型
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Resume{},
		&model.ResumeAnalysis{},
		&model.InterviewSession{},
		&model.InterviewMessage{},
		&model.InterviewReport{},
	)
}
