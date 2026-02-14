package handler

import (
	"log"
	"net/http"

	"github.com/agent/server/internal/service"
	"github.com/agent/server/internal/ws"
	"github.com/agent/server/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 开发环境允许所有来源
	},
}

// InterviewHandler 面试 HTTP 处理器
type InterviewHandler struct {
	svc           *service.InterviewService
	hub           *ws.Hub
	sessionStates map[string]map[string]interface{} // sessionID -> Agent 状态（内存缓存）
}

// NewInterviewHandler 创建面试处理器
func NewInterviewHandler(svc *service.InterviewService, hub *ws.Hub) *InterviewHandler {
	return &InterviewHandler{
		svc:           svc,
		hub:           hub,
		sessionStates: make(map[string]map[string]interface{}),
	}
}

// CreateInterviewRequest 创建面试请求体
type CreateInterviewRequest struct {
	ResumeID       string `json:"resume_id" binding:"required"`
	Mode           string `json:"mode" binding:"required"`
	TargetCompany  string `json:"target_company"`
	TargetPosition string `json:"target_position"`
}

// Create 创建面试会话 POST /api/interviews
func (h *InterviewHandler) Create(c *gin.Context) {
	var req CreateInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: resume_id 和 mode 为必填")
		return
	}

	resumeID, err := uuid.Parse(req.ResumeID)
	if err != nil {
		response.BadRequest(c, "无效的简历 ID")
		return
	}

	result, err := h.svc.CreateSession(defaultUserID, &service.CreateSessionRequest{
		ResumeID:       resumeID,
		Mode:           req.Mode,
		TargetCompany:  req.TargetCompany,
		TargetPosition: req.TargetPosition,
	})
	if err != nil {
		log.Printf("[错误] 创建面试失败: %v", err)
		response.InternalError(c, err.Error())
		return
	}

	// 缓存 Agent 状态
	h.sessionStates[result.Session.ID.String()] = result.SessionState

	response.Created(c, gin.H{
		"session_id":     result.Session.ID,
		"first_question": result.FirstQuestion,
	})
}

// GetByID 获取会话详情 GET /api/interviews/:id
func (h *InterviewHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的会话 ID")
		return
	}

	session, messages, err := h.svc.GetSession(id)
	if err != nil {
		response.NotFound(c, "面试会话不存在")
		return
	}

	response.Success(c, gin.H{
		"session":  session,
		"messages": messages,
	})
}

// WebSocket 面试 WebSocket 连接 GET /api/interviews/:id/ws
func (h *InterviewHandler) WebSocket(c *gin.Context) {
	sessionID := c.Param("id")
	id, err := uuid.Parse(sessionID)
	if err != nil {
		response.BadRequest(c, "无效的会话 ID")
		return
	}

	// 验证会话存在
	session, _, err := h.svc.GetSession(id)
	if err != nil {
		response.NotFound(c, "面试会话不存在")
		return
	}
	if session.Status != "active" {
		response.BadRequest(c, "面试会话已结束")
		return
	}

	// 升级为 WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("[错误] WebSocket 升级失败: %v", err)
		return
	}

	client := ws.NewClient(h.hub, conn, sessionID)
	h.hub.Register(client)

	go client.WritePump()
	go client.ReadPump(func(sid string, msg *ws.Message) {
		h.handleWSMessage(sid, msg)
	})
}

// handleWSMessage 处理 WebSocket 消息
func (h *InterviewHandler) handleWSMessage(sessionID string, msg *ws.Message) {
	if msg.Type != "answer" {
		return
	}

	id, _ := uuid.Parse(sessionID)
	state := h.sessionStates[sessionID]

	agentResp, err := h.svc.HandleAnswer(id, msg.Content, state)
	if err != nil {
		log.Printf("[错误] 处理面试回答失败: %v", err)
		h.hub.SendToSession(sessionID, &ws.Message{
			Type:    "error",
			Content: "处理回答时出错，请重试",
		})
		return
	}

	// 更新状态
	h.sessionStates[sessionID] = agentResp.SessionState

	if agentResp.Finished {
		// 面试结束，生成报告
		report, err := h.svc.EndSession(id, agentResp.SessionState)
		if err != nil {
			log.Printf("[错误] 生成报告失败: %v", err)
			return
		}
		h.hub.SendToSession(sessionID, &ws.Message{
			Type:     "end",
			ReportID: report.ID.String(),
		})
		delete(h.sessionStates, sessionID)
	} else {
		// 发送反馈 + 下一个问题
		h.hub.SendToSession(sessionID, &ws.Message{
			Type:    "question",
			Content: agentResp.NextQuestion,
		})
	}
}

// End 结束面试 POST /api/interviews/:id/end
func (h *InterviewHandler) End(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的会话 ID")
		return
	}

	state := h.sessionStates[id.String()]
	report, err := h.svc.EndSession(id, state)
	if err != nil {
		log.Printf("[错误] 结束面试失败: %v", err)
		response.InternalError(c, err.Error())
		return
	}

	delete(h.sessionStates, id.String())
	response.Success(c, gin.H{"report_id": report.ID})
}

// GetReport 获取面试报告 GET /api/interviews/:id/report
func (h *InterviewHandler) GetReport(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "无效的会话 ID")
		return
	}

	report, err := h.svc.GetReport(id)
	if err != nil {
		response.NotFound(c, "面试报告不存在")
		return
	}

	response.Success(c, report)
}
