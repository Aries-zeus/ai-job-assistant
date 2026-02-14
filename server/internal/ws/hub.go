package ws

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second    // 写超时
	pongWait       = 60 * time.Second    // 等待 pong 超时
	pingPeriod     = (pongWait * 9) / 10 // 发送 ping 周期
	maxMessageSize = 8192                // 最大消息大小
)

// Message WebSocket 消息结构
type Message struct {
	Type     string      `json:"type"` // question/answer/feedback/end/stream
	Content  string      `json:"content,omitempty"`
	Sequence int         `json:"sequence,omitempty"`
	Rating   string      `json:"rating,omitempty"`
	FollowUp string      `json:"follow_up,omitempty"`
	ReportID string      `json:"report_id,omitempty"`
	Done     *bool       `json:"done,omitempty"`
	Extra    interface{} `json:"extra,omitempty"`
}

// Client WebSocket 客户端连接
type Client struct {
	hub       *Hub
	conn      *websocket.Conn
	send      chan []byte
	SessionID string
}

// Hub WebSocket 连接管理中心
type Hub struct {
	mu         sync.RWMutex
	clients    map[string]*Client // sessionID -> client
	register   chan *Client
	unregister chan *Client
}

// NewHub 创建 Hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run 运行 Hub 主循环
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.SessionID] = client
			h.mu.Unlock()
			log.Printf("[WS] 客户端连接: session=%s", client.SessionID)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.SessionID]; ok {
				delete(h.clients, client.SessionID)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("[WS] 客户端断开: session=%s", client.SessionID)
		}
	}
}

// Register 注册客户端连接
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// SendToSession 向指定会话发送消息
func (h *Hub) SendToSession(sessionID string, msg *Message) {
	h.mu.RLock()
	client, ok := h.clients[sessionID]
	h.mu.RUnlock()

	if !ok {
		log.Printf("[WS] 会话 %s 无活跃连接", sessionID)
		return
	}

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[WS] 消息序列化失败: %v", err)
		return
	}

	select {
	case client.send <- data:
	default:
		log.Printf("[WS] 会话 %s 发送缓冲区已满", sessionID)
	}
}

// NewClient 创建客户端连接
func NewClient(hub *Hub, conn *websocket.Conn, sessionID string) *Client {
	return &Client{
		hub:       hub,
		conn:      conn,
		send:      make(chan []byte, 256),
		SessionID: sessionID,
	}
}

// ReadPump 读取消息的 goroutine
func (c *Client) ReadPump(handleMessage func(sessionID string, msg *Message)) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, rawMsg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[WS] 读取错误: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(rawMsg, &msg); err != nil {
			log.Printf("[WS] 消息解析失败: %v", err)
			continue
		}

		handleMessage(c.SessionID, &msg)
	}
}

// WritePump 写入消息的 goroutine
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
