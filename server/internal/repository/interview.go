package repository

import (
	"github.com/agent/server/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// InterviewRepo 面试数据访问层
type InterviewRepo struct {
	db *gorm.DB
}

// NewInterviewRepo 创建面试数据访问层
func NewInterviewRepo(db *gorm.DB) *InterviewRepo {
	return &InterviewRepo{db: db}
}

// CreateSession 创建面试会话
func (r *InterviewRepo) CreateSession(session *model.InterviewSession) error {
	return r.db.Create(session).Error
}

// GetSession 获取面试会话
func (r *InterviewRepo) GetSession(id uuid.UUID) (*model.InterviewSession, error) {
	var session model.InterviewSession
	if err := r.db.First(&session, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

// UpdateSession 更新面试会话
func (r *InterviewRepo) UpdateSession(session *model.InterviewSession) error {
	return r.db.Save(session).Error
}

// AddMessage 添加面试消息
func (r *InterviewRepo) AddMessage(msg *model.InterviewMessage) error {
	return r.db.Create(msg).Error
}

// GetMessages 获取会话的所有消息（按序号排序）
func (r *InterviewRepo) GetMessages(sessionID uuid.UUID) ([]model.InterviewMessage, error) {
	var messages []model.InterviewMessage
	err := r.db.Where("session_id = ?", sessionID).Order("sequence ASC").Find(&messages).Error
	return messages, err
}

// GetNextSequence 获取下一个消息序号
func (r *InterviewRepo) GetNextSequence(sessionID uuid.UUID) (int, error) {
	var maxSeq int
	err := r.db.Model(&model.InterviewMessage{}).
		Where("session_id = ?", sessionID).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).Error
	return maxSeq + 1, err
}

// SaveReport 保存面试报告
func (r *InterviewRepo) SaveReport(report *model.InterviewReport) error {
	return r.db.Create(report).Error
}

// GetReport 获取面试报告
func (r *InterviewRepo) GetReport(sessionID uuid.UUID) (*model.InterviewReport, error) {
	var report model.InterviewReport
	if err := r.db.First(&report, "session_id = ?", sessionID).Error; err != nil {
		return nil, err
	}
	return &report, nil
}
