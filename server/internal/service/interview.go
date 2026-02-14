package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/agent/server/internal/model"
	"github.com/agent/server/internal/repository"
	"github.com/google/uuid"
)

// InterviewService 面试业务逻辑
type InterviewService struct {
	repo       *repository.InterviewRepo
	resumeRepo *repository.ResumeRepo
	agent      *AgentClient
}

// NewInterviewService 创建面试服务
func NewInterviewService(repo *repository.InterviewRepo, resumeRepo *repository.ResumeRepo, agent *AgentClient) *InterviewService {
	return &InterviewService{repo: repo, resumeRepo: resumeRepo, agent: agent}
}

// CreateSessionRequest 创建会话请求
type CreateSessionRequest struct {
	ResumeID       uuid.UUID `json:"resume_id"`
	Mode           string    `json:"mode"`
	TargetCompany  string    `json:"target_company"`
	TargetPosition string    `json:"target_position"`
}

// CreateSessionResult 创建会话结果
type CreateSessionResult struct {
	Session       *model.InterviewSession `json:"session"`
	FirstQuestion string                  `json:"first_question"`
	SessionState  map[string]interface{}  `json:"session_state"`
}

// CreateSession 创建面试会话并获取第一个问题
func (s *InterviewService) CreateSession(userID uuid.UUID, req *CreateSessionRequest) (*CreateSessionResult, error) {
	// 1. 获取简历数据
	resume, err := s.resumeRepo.GetByID(req.ResumeID)
	if err != nil {
		return nil, fmt.Errorf("简历不存在: %w", err)
	}

	var resumeData map[string]interface{}
	if err := json.Unmarshal(resume.StructuredData, &resumeData); err != nil {
		resumeData = map[string]interface{}{"raw_text": resume.RawText}
	}
	// 同时传入 raw_text 以确保 Agent 有足够信息
	resumeData["raw_text"] = resume.RawText

	// 2. 调用 Agent 开始面试
	agentResp, err := s.agent.StartInterview(&InterviewStartRequest{
		ResumeData:     resumeData,
		Mode:           req.Mode,
		TargetCompany:  req.TargetCompany,
		TargetPosition: req.TargetPosition,
	})
	if err != nil {
		return nil, fmt.Errorf("Agent 开始面试失败: %w", err)
	}

	// 3. 创建会话记录
	session := &model.InterviewSession{
		UserID:         userID,
		ResumeID:       req.ResumeID,
		Mode:           req.Mode,
		Status:         "active",
		TargetCompany:  req.TargetCompany,
		TargetPosition: req.TargetPosition,
		QuestionCount:  1,
	}
	if err := s.repo.CreateSession(session); err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	// 4. 保存面试官的第一个问题
	msg := &model.InterviewMessage{
		SessionID: session.ID,
		Role:      "interviewer",
		Content:   agentResp.Question,
		Sequence:  1,
	}
	if err := s.repo.AddMessage(msg); err != nil {
		return nil, fmt.Errorf("保存消息失败: %w", err)
	}

	return &CreateSessionResult{
		Session:       session,
		FirstQuestion: agentResp.Question,
		SessionState:  agentResp.SessionState,
	}, nil
}

// GetSession 获取会话详情
func (s *InterviewService) GetSession(sessionID uuid.UUID) (*model.InterviewSession, []model.InterviewMessage, error) {
	session, err := s.repo.GetSession(sessionID)
	if err != nil {
		return nil, nil, err
	}
	messages, err := s.repo.GetMessages(sessionID)
	if err != nil {
		return nil, nil, err
	}
	return session, messages, nil
}

// HandleAnswer 处理面试回答
func (s *InterviewService) HandleAnswer(sessionID uuid.UUID, answer string, sessionState map[string]interface{}) (*InterviewAnswerResponse, error) {
	// 1. 获取下一个序号
	seq, err := s.repo.GetNextSequence(sessionID)
	if err != nil {
		return nil, fmt.Errorf("获取序号失败: %w", err)
	}

	// 2. 保存候选人回答
	candidateMsg := &model.InterviewMessage{
		SessionID: sessionID,
		Role:      "candidate",
		Content:   answer,
		Sequence:  seq,
	}
	if err := s.repo.AddMessage(candidateMsg); err != nil {
		return nil, fmt.Errorf("保存回答失败: %w", err)
	}

	// 3. 调用 Agent 处理回答
	agentResp, err := s.agent.AnswerInterview(&InterviewAnswerRequest{
		SessionState: sessionState,
		Answer:       answer,
	})
	if err != nil {
		return nil, fmt.Errorf("Agent 处理回答失败: %w", err)
	}

	// 4. 保存面试官反馈/下一个问题
	feedbackJSON, _ := json.Marshal(agentResp.Feedback)
	content := agentResp.NextQuestion
	if content == "" {
		// 面试结束时，content 为反馈总结
		if v, ok := agentResp.Feedback["content"]; ok {
			content = fmt.Sprintf("%v", v)
		}
	}

	interviewerMsg := &model.InterviewMessage{
		SessionID: sessionID,
		Role:      "interviewer",
		Content:   content,
		Feedback:  feedbackJSON,
		Sequence:  seq + 1,
	}
	if err := s.repo.AddMessage(interviewerMsg); err != nil {
		return nil, fmt.Errorf("保存面试官消息失败: %w", err)
	}

	// 5. 更新会话问题计数
	session, _ := s.repo.GetSession(sessionID)
	if session != nil {
		session.QuestionCount = (seq + 1) / 2
		_ = s.repo.UpdateSession(session)
	}

	return agentResp, nil
}

// EndSession 结束面试并生成报告
func (s *InterviewService) EndSession(sessionID uuid.UUID, sessionState map[string]interface{}) (*model.InterviewReport, error) {
	// 1. 获取会话和消息
	session, err := s.repo.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("会话不存在: %w", err)
	}

	messages, err := s.repo.GetMessages(sessionID)
	if err != nil {
		return nil, fmt.Errorf("获取消息失败: %w", err)
	}

	// 2. 构造消息数据
	msgData := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		msgData[i] = map[string]interface{}{
			"role":    msg.Role,
			"content": msg.Content,
		}
	}

	// 3. 调用 Agent 生成报告
	reportResp, err := s.agent.GenerateReport(&InterviewReportRequest{
		SessionState: sessionState,
		Messages:     msgData,
	})
	if err != nil {
		return nil, fmt.Errorf("生成报告失败: %w", err)
	}

	// 4. 保存报告
	domainJSON, _ := json.Marshal(reportResp.DomainScores)
	weakJSON, _ := json.Marshal(reportResp.Weaknesses)
	strengthJSON, _ := json.Marshal(reportResp.Strengths)
	recomJSON, _ := json.Marshal(reportResp.Recommendations)

	report := &model.InterviewReport{
		SessionID:       sessionID,
		OverallRating:   reportResp.OverallRating,
		OverallScore:    reportResp.OverallScore,
		DomainScores:    domainJSON,
		Weaknesses:      weakJSON,
		Strengths:       strengthJSON,
		Recommendations: recomJSON,
		Summary:         reportResp.Summary,
	}
	if err := s.repo.SaveReport(report); err != nil {
		return nil, fmt.Errorf("保存报告失败: %w", err)
	}

	// 5. 更新会话状态
	now := time.Now()
	session.Status = "completed"
	session.EndedAt = &now
	_ = s.repo.UpdateSession(session)

	return report, nil
}

// GetReport 获取面试报告
func (s *InterviewService) GetReport(sessionID uuid.UUID) (*model.InterviewReport, error) {
	return s.repo.GetReport(sessionID)
}
