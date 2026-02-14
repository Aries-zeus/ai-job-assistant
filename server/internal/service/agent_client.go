package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// AgentClient Python Agent HTTP 客户端
type AgentClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewAgentClient 创建 Agent 客户端
func NewAgentClient(host, port string) *AgentClient {
	return &AgentClient{
		baseURL: fmt.Sprintf("http://%s:%s", host, port),
		httpClient: &http.Client{
			Timeout: 120 * time.Second, // 分析类操作可能耗时较长
		},
	}
}

// ---- 请求/响应结构体 ----

// ResumeParseRequest 简历解析请求
type ResumeParseRequest struct {
	FilePath string `json:"file_path"`
	FileType string `json:"file_type"`
}

// ResumeParseResponse 简历解析响应
type ResumeParseResponse struct {
	RawText        string                 `json:"raw_text"`
	StructuredData map[string]interface{} `json:"structured_data"`
}

// ResumeAnalyzeRequest 简历分析请求
type ResumeAnalyzeRequest struct {
	RawText        string                 `json:"raw_text"`
	StructuredData map[string]interface{} `json:"structured_data"`
	TargetJD       string                 `json:"target_jd,omitempty"`
}

// ResumeAnalyzeResponse 简历分析响应
type ResumeAnalyzeResponse struct {
	Scores            map[string]int           `json:"scores"`
	TotalScore        int                      `json:"total_score"`
	Suggestions       []map[string]interface{} `json:"suggestions"`
	OptimizedSections []map[string]interface{} `json:"optimized_sections"`
}

// InterviewStartRequest 开始面试请求
type InterviewStartRequest struct {
	ResumeData     map[string]interface{} `json:"resume_data"`
	Mode           string                 `json:"mode"`
	TargetCompany  string                 `json:"target_company,omitempty"`
	TargetPosition string                 `json:"target_position,omitempty"`
}

// InterviewStartResponse 开始面试响应
type InterviewStartResponse struct {
	Question     string                 `json:"question"`
	SessionState map[string]interface{} `json:"session_state"`
}

// InterviewAnswerRequest 面试回答请求
type InterviewAnswerRequest struct {
	SessionState map[string]interface{} `json:"session_state"`
	Answer       string                 `json:"answer"`
}

// InterviewAnswerResponse 面试回答响应
type InterviewAnswerResponse struct {
	Feedback     map[string]interface{} `json:"feedback"`
	NextQuestion string                 `json:"next_question,omitempty"`
	SessionState map[string]interface{} `json:"session_state"`
	Finished     bool                   `json:"finished"`
}

// InterviewReportRequest 面试报告请求
type InterviewReportRequest struct {
	SessionState map[string]interface{}   `json:"session_state"`
	Messages     []map[string]interface{} `json:"messages"`
}

// InterviewReportResponse 面试报告响应
type InterviewReportResponse struct {
	OverallRating   string                   `json:"overall_rating"`
	OverallScore    int                      `json:"overall_score"`
	DomainScores    map[string]interface{}   `json:"domain_scores"`
	Weaknesses      []map[string]interface{} `json:"weaknesses"`
	Strengths       []map[string]interface{} `json:"strengths"`
	Recommendations []map[string]interface{} `json:"recommendations"`
	Summary         string                   `json:"summary"`
}

// ---- API 调用方法 ----

// ParseResume 解析简历文件
func (c *AgentClient) ParseResume(req *ResumeParseRequest) (*ResumeParseResponse, error) {
	var resp ResumeParseResponse
	if err := c.post("/agent/resume/parse", req, &resp); err != nil {
		return nil, fmt.Errorf("解析简历失败: %w", err)
	}
	return &resp, nil
}

// AnalyzeResume 分析简历
func (c *AgentClient) AnalyzeResume(req *ResumeAnalyzeRequest) (*ResumeAnalyzeResponse, error) {
	var resp ResumeAnalyzeResponse
	if err := c.post("/agent/resume/analyze", req, &resp); err != nil {
		return nil, fmt.Errorf("分析简历失败: %w", err)
	}
	return &resp, nil
}

// StartInterview 开始面试
func (c *AgentClient) StartInterview(req *InterviewStartRequest) (*InterviewStartResponse, error) {
	var resp InterviewStartResponse
	if err := c.post("/agent/interview/start", req, &resp); err != nil {
		return nil, fmt.Errorf("开始面试失败: %w", err)
	}
	return &resp, nil
}

// AnswerInterview 处理面试回答
func (c *AgentClient) AnswerInterview(req *InterviewAnswerRequest) (*InterviewAnswerResponse, error) {
	var resp InterviewAnswerResponse
	if err := c.post("/agent/interview/answer", req, &resp); err != nil {
		return nil, fmt.Errorf("处理面试回答失败: %w", err)
	}
	return &resp, nil
}

// GenerateReport 生成面试报告
func (c *AgentClient) GenerateReport(req *InterviewReportRequest) (*InterviewReportResponse, error) {
	var resp InterviewReportResponse
	if err := c.post("/agent/interview/report", req, &resp); err != nil {
		return nil, fmt.Errorf("生成面试报告失败: %w", err)
	}
	return &resp, nil
}

// HealthCheck 健康检查
func (c *AgentClient) HealthCheck() error {
	resp, err := c.httpClient.Get(c.baseURL + "/agent/health")
	if err != nil {
		return fmt.Errorf("Agent 健康检查失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Agent 健康检查返回 %d", resp.StatusCode)
	}
	return nil
}

// post 通用 POST 请求
func (c *AgentClient) post(path string, body interface{}, result interface{}) error {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+path, "application/json", bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("请求 Agent 失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Agent 返回错误 %d: %s", resp.StatusCode, string(respBody))
	}

	if err := json.Unmarshal(respBody, result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	return nil
}
