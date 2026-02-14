package handler

import (
	"log"

	"github.com/agent/server/internal/service"
	"github.com/agent/server/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 默认用户 ID (Phase 1 无登录)
var defaultUserID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

// ResumeHandler 简历 HTTP 处理器
type ResumeHandler struct {
	svc *service.ResumeService
}

// NewResumeHandler 创建简历处理器
func NewResumeHandler(svc *service.ResumeService) *ResumeHandler {
	return &ResumeHandler{svc: svc}
}

// Upload 上传简历 POST /api/resumes/upload
func (h *ResumeHandler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请上传文件 (form field: file)")
		return
	}
	defer file.Close()

	resume, err := h.svc.Upload(defaultUserID, file, header)
	if err != nil {
		log.Printf("[错误] 上传简历失败: %v", err)
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, gin.H{
		"id":        resume.ID,
		"filename":  resume.Filename,
		"file_type": resume.FileType,
	})
}

// List 简历列表 GET /api/resumes
func (h *ResumeHandler) List(c *gin.Context) {
	resumes, err := h.svc.List(defaultUserID)
	if err != nil {
		response.InternalError(c, "获取简历列表失败")
		return
	}

	// 返回精简列表
	items := make([]gin.H, len(resumes))
	for i, r := range resumes {
		items[i] = gin.H{
			"id":         r.ID,
			"filename":   r.Filename,
			"file_type":  r.FileType,
			"created_at": r.CreatedAt,
		}
	}
	response.Success(c, items)
}

// GetByID 简历详情 GET /api/resumes/:id
func (h *ResumeHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的简历 ID")
		return
	}

	resume, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(c, "简历不存在")
		return
	}

	response.Success(c, resume)
}

// AnalyzeRequest 分析请求体
type AnalyzeRequest struct {
	TargetJD string `json:"target_jd"`
}

// Analyze 触发简历分析 POST /api/resumes/:id/analyze
func (h *ResumeHandler) Analyze(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的简历 ID")
		return
	}

	var req AnalyzeRequest
	_ = c.ShouldBindJSON(&req) // target_jd 是可选的

	analysis, err := h.svc.Analyze(id, req.TargetJD)
	if err != nil {
		log.Printf("[错误] 简历分析失败: %v", err)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{"analysis_id": analysis.ID})
}

// GetAnalysis 获取分析结果 GET /api/resumes/:id/analysis
func (h *ResumeHandler) GetAnalysis(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的简历 ID")
		return
	}

	analysis, err := h.svc.GetAnalysis(id)
	if err != nil {
		response.NotFound(c, "分析结果不存在，请先触发分析")
		return
	}

	response.Success(c, analysis)
}
