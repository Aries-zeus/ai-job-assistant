package service

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"mime/multipart"

	"github.com/agent/server/internal/model"
	"github.com/agent/server/internal/repository"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// ResumeService 简历业务逻辑
type ResumeService struct {
	repo      *repository.ResumeRepo
	agent     *AgentClient
	uploadDir string
}

// NewResumeService 创建简历服务
func NewResumeService(repo *repository.ResumeRepo, agent *AgentClient, uploadDir string) *ResumeService {
	// 确保上传目录存在
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Printf("[警告] 创建上传目录失败: %v", err)
	}
	return &ResumeService{repo: repo, agent: agent, uploadDir: uploadDir}
}

// Upload 上传简历文件并解析
func (s *ResumeService) Upload(userID uuid.UUID, file multipart.File, header *multipart.FileHeader) (*model.Resume, error) {
	// 1. 检查文件类型
	ext := filepath.Ext(header.Filename)
	fileType := ""
	switch ext {
	case ".pdf":
		fileType = "pdf"
	case ".docx":
		fileType = "docx"
	case ".md":
		fileType = "md"
	default:
		return nil, fmt.Errorf("不支持的文件类型: %s，仅支持 PDF/DOCX/Markdown", ext)
	}

	// 2. 保存文件到磁盘
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filePath := filepath.Join(s.uploadDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("创建文件失败: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return nil, fmt.Errorf("写入文件失败: %w", err)
	}

	// 3. 调用 Agent 解析简历
	parseResp, err := s.agent.ParseResume(&ResumeParseRequest{
		FilePath: filePath,
		FileType: fileType,
	})

	var rawText string
	var structuredJSON datatypes.JSON

	if err != nil {
		// 解析失败不阻塞上传，记录日志
		log.Printf("[警告] 简历解析失败，稍后可重新触发: %v", err)
		rawText = ""
		structuredJSON = datatypes.JSON([]byte("{}"))
	} else {
		rawText = parseResp.RawText
		structuredBytes, _ := json.Marshal(parseResp.StructuredData)
		structuredJSON = datatypes.JSON(structuredBytes)
	}

	// 4. 存入数据库
	resume := &model.Resume{
		UserID:         userID,
		Filename:       header.Filename,
		FilePath:       filePath,
		FileType:       fileType,
		RawText:        rawText,
		StructuredData: structuredJSON,
	}
	if err := s.repo.Create(resume); err != nil {
		return nil, fmt.Errorf("保存简历记录失败: %w", err)
	}

	return resume, nil
}

// GetByID 获取简历详情
func (s *ResumeService) GetByID(id uuid.UUID) (*model.Resume, error) {
	return s.repo.GetByID(id)
}

// List 获取简历列表
func (s *ResumeService) List(userID uuid.UUID) ([]model.Resume, error) {
	return s.repo.List(userID)
}

// Analyze 触发简历分析
func (s *ResumeService) Analyze(resumeID uuid.UUID, targetJD string) (*model.ResumeAnalysis, error) {
	// 1. 获取简历数据
	resume, err := s.repo.GetByID(resumeID)
	if err != nil {
		return nil, fmt.Errorf("简历不存在: %w", err)
	}

	// 2. 解析 structured_data
	var structuredData map[string]interface{}
	if err := json.Unmarshal(resume.StructuredData, &structuredData); err != nil {
		structuredData = make(map[string]interface{})
	}

	// 3. 调用 Agent 分析
	analyzeResp, err := s.agent.AnalyzeResume(&ResumeAnalyzeRequest{
		RawText:        resume.RawText,
		StructuredData: structuredData,
		TargetJD:       targetJD,
	})
	if err != nil {
		return nil, fmt.Errorf("简历分析失败: %w", err)
	}

	// 4. 组装并保存分析结果
	suggestionsBytes, _ := json.Marshal(analyzeResp.Suggestions)
	optimizedBytes, _ := json.Marshal(analyzeResp.OptimizedSections)

	analysis := &model.ResumeAnalysis{
		ResumeID:            resumeID,
		ScoreCompleteness:   analyzeResp.Scores["completeness"],
		ScoreDepth:          analyzeResp.Scores["depth"],
		ScoreQuantification: analyzeResp.Scores["quantification"],
		ScoreKeywords:       analyzeResp.Scores["keywords"],
		ScoreReadability:    analyzeResp.Scores["readability"],
		TotalScore:          analyzeResp.TotalScore,
		Suggestions:         datatypes.JSON(suggestionsBytes),
		OptimizedSections:   datatypes.JSON(optimizedBytes),
	}
	if err := s.repo.SaveAnalysis(analysis); err != nil {
		return nil, fmt.Errorf("保存分析结果失败: %w", err)
	}

	return analysis, nil
}

// GetAnalysis 获取分析结果
func (s *ResumeService) GetAnalysis(resumeID uuid.UUID) (*model.ResumeAnalysis, error) {
	return s.repo.GetAnalysis(resumeID)
}
