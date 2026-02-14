# AI 求职助手 Agent — 详细需求与技术设计文档

## 一、项目概述

### 1.1 产品定位
面向开发者的 AI 求职助手，覆盖「简历打磨」→「项目提炼」→「模拟面试」完整求职链路。

### 1.2 技术架构
采用**三服务架构**，各服务职责清晰：

| 服务 | 语言/框架 | 职责 |
|---|---|---|
| **web** | React + Vite + TS | 用户界面，交互逻辑 |
| **server** | Go + Gin | 业务 API、数据管理、文件存储、会话管理 |
| **agent** | Python + FastAPI + LangGraph | AI Agent 编排、模型调用、简历解析、爬虫 |

```mermaid
graph LR
    Browser["浏览器"] -->|"HTTP/WS"| Go["Go Server :8080"]
    Go -->|"HTTP"| Py["Python Agent :8000"]
    Go --> PG["PostgreSQL :5432"]
    Go --> RD["Redis :6379"]
    Py -->|"通用接口"| LLM["LLM API"]
```

### 1.3 已确认决策
- 模型：通用接口（OpenAI / Claude / DeepSeek / Qwen 可切换）
- 部署：本地运行 (Docker Compose)
- 面经平台：牛客、力扣、V2EX、脉脉、掘金
- 简历格式：PDF + Word (.docx) + Markdown

---

## 二、目录结构

```
f:\agent\
├── docker-compose.yml
├── README.md
│
├── web/                          # React 前端
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── index.html
│   └── src/
│       ├── main.tsx
│       ├── App.tsx
│       ├── routes/               # 页面路由
│       │   ├── index.tsx
│       │   ├── ResumeUpload.tsx      # 简历上传页
│       │   ├── ResumeAnalysis.tsx    # 简历分析结果页
│       │   ├── Interview.tsx         # 模拟面试对话页
│       │   ├── InterviewReport.tsx   # 面试报告页
│       │   ├── Experience.tsx        # 面经浏览页 (Phase 3)
│       │   └── ExperienceAnalysis.tsx# 考点分析页 (Phase 3)
│       ├── components/
│       │   ├── Layout/               # 布局组件
│       │   ├── ResumeUploader/       # 文件上传组件
│       │   ├── RadarChart/           # 评分雷达图
│       │   ├── ChatWindow/           # 对话窗口
│       │   ├── MessageBubble/        # 消息气泡
│       │   └── ReportCard/           # 报告卡片
│       ├── hooks/                # 自定义 hooks
│       │   ├── useWebSocket.ts
│       │   └── useResume.ts
│       ├── services/             # API 调用层
│       │   ├── api.ts
│       │   ├── resumeApi.ts
│       │   └── interviewApi.ts
│       ├── stores/               # 状态管理 (Zustand)
│       │   ├── resumeStore.ts
│       │   └── interviewStore.ts
│       ├── types/                # TypeScript 类型
│       │   └── index.ts
│       └── styles/               # 全局样式
│           └── index.css
│
├── server/                       # Go 后端
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── config/
│   │   └── config.go                # 配置加载
│   ├── internal/
│   │   ├── handler/                 # HTTP 处理器
│   │   │   ├── resume.go
│   │   │   ├── interview.go
│   │   │   └── experience.go
│   │   ├── service/                 # 业务逻辑
│   │   │   ├── resume.go
│   │   │   ├── interview.go
│   │   │   └── agent_client.go      # 调用 Python Agent
│   │   ├── model/                   # 数据模型
│   │   │   ├── resume.go
│   │   │   ├── interview.go
│   │   │   └── experience.go
│   │   ├── repository/              # 数据访问层
│   │   │   ├── resume.go
│   │   │   └── interview.go
│   │   ├── middleware/              # 中间件
│   │   │   └── cors.go
│   │   └── ws/                      # WebSocket 管理
│   │       └── hub.go
│   └── pkg/                         # 公共工具
│       └── response/
│           └── response.go
│
└── agent/                        # Python AI Agent
    ├── pyproject.toml
    ├── requirements.txt
    ├── main.py                      # FastAPI 入口
    ├── config.py                    # 配置
    ├── api/
    │   ├── routes.py                # API 路由
    │   └── schemas.py               # Pydantic 模型
    ├── agents/
    │   ├── resume_analyzer.py       # 简历分析 Agent (LangGraph)
    │   ├── interviewer.py           # 面试官 Agent (LangGraph)
    │   ├── code_extractor.py        # 代码提炼 Agent (Phase 2)
    │   └── exp_analyzer.py          # 面经分析 Agent (Phase 3)
    ├── llm/
    │   ├── base.py                  # 通用模型接口
    │   ├── openai_provider.py
    │   ├── claude_provider.py
    │   └── factory.py               # 模型工厂
    ├── parsers/
    │   ├── pdf_parser.py
    │   ├── docx_parser.py
    │   └── markdown_parser.py
    ├── prompts/
    │   ├── resume_analysis.py       # 简历分析 prompts
    │   └── interviewer.py           # 面试官 prompts
    └── crawlers/                    # Phase 3
        ├── base.py
        └── nowcoder.py
```

---

## 三、数据库设计 (PostgreSQL)

### 3.1 ER 图

```mermaid
erDiagram
    USER ||--o{ RESUME : uploads
    RESUME ||--o{ RESUME_ANALYSIS : has
    USER ||--o{ INTERVIEW_SESSION : starts
    INTERVIEW_SESSION ||--o{ INTERVIEW_MESSAGE : contains
    INTERVIEW_SESSION ||--|| INTERVIEW_REPORT : generates

    USER {
        uuid id PK
        string username
        string email
        timestamp created_at
    }

    RESUME {
        uuid id PK
        uuid user_id FK
        string filename
        string file_path
        string file_type "pdf/docx/md"
        text raw_text "解析后纯文本"
        jsonb structured_data "结构化数据"
        timestamp created_at
    }

    RESUME_ANALYSIS {
        uuid id PK
        uuid resume_id FK
        int score_completeness "完整度 0-100"
        int score_depth "技术深度 0-100"
        int score_quantification "量化指标 0-100"
        int score_keywords "关键词 0-100"
        int score_readability "可读性 0-100"
        int total_score "总分 0-100"
        jsonb suggestions "逐段建议 JSON"
        jsonb optimized_sections "优化后段落"
        timestamp created_at
    }

    INTERVIEW_SESSION {
        uuid id PK
        uuid user_id FK
        uuid resume_id FK
        string mode "resume_drill/baguwen/scenario/comprehensive"
        string status "active/completed/cancelled"
        string target_company "目标公司(可选)"
        string target_position "目标岗位(可选)"
        int question_count
        timestamp started_at
        timestamp ended_at
    }

    INTERVIEW_MESSAGE {
        uuid id PK
        uuid session_id FK
        string role "interviewer/candidate"
        text content
        jsonb feedback "AI反馈(仅面试官消息后)"
        int sequence
        timestamp created_at
    }

    INTERVIEW_REPORT {
        uuid id PK
        uuid session_id FK
        string overall_rating "A/B/C/D/E"
        int overall_score "0-100"
        jsonb domain_scores "各领域得分"
        jsonb weaknesses "薄弱环节"
        jsonb strengths "优势"
        jsonb recommendations "学习建议"
        text summary "总结文字"
        timestamp created_at
    }
```

### 3.2 面经相关表 (Phase 3)

```mermaid
erDiagram
    EXPERIENCE ||--o{ EXPERIENCE_QUESTION : contains
    EXPERIENCE_QUESTION }o--o{ TOPIC_TAG : tagged_with

    EXPERIENCE {
        uuid id PK
        string company
        string position
        string source "nowcoder/leetcode/v2ex/maimai/juejin/user"
        int round "面试轮次"
        text raw_content
        string difficulty "easy/medium/hard"
        date interview_date
        timestamp crawled_at
    }

    EXPERIENCE_QUESTION {
        uuid id PK
        uuid experience_id FK
        text question
        text answer "标准答案(AI生成)"
        string category "八股/场景/项目/算法/HR"
    }

    TOPIC_TAG {
        uuid id PK
        string name "如: Redis缓存/JVM调优"
        string domain "如: 数据库/JVM/网络"
        int frequency "出现频次"
    }
```

---

## 四、Go 后端 API 设计

### 4.1 简历相关

| 方法 | 路径 | 说明 | 请求体 | 响应 |
|---|---|---|---|---|
| POST | `/api/resumes/upload` | 上传简历文件 | `multipart/form-data: file` | `{ id, filename, file_type }` |
| GET | `/api/resumes/:id` | 获取简历详情 | — | `{ id, raw_text, structured_data }` |
| GET | `/api/resumes` | 简历列表 | — | `[{ id, filename, created_at }]` |
| POST | `/api/resumes/:id/analyze` | 触发简历分析 | `{ target_jd? }` | `{ analysis_id }` |
| GET | `/api/resumes/:id/analysis` | 获取分析结果 | — | `{ scores, suggestions, ... }` |

### 4.2 面试相关

| 方法 | 路径 | 说明 | 请求体 | 响应 |
|---|---|---|---|---|
| POST | `/api/interviews` | 创建面试会话 | `{ resume_id, mode, target_company?, target_position? }` | `{ session_id }` |
| GET | `/api/interviews/:id` | 获取会话详情 | — | `{ session, messages }` |
| WS | `/api/interviews/:id/ws` | 面试 WebSocket | — | 实时消息流 |
| POST | `/api/interviews/:id/end` | 结束面试 | — | `{ report_id }` |
| GET | `/api/interviews/:id/report` | 获取面试报告 | — | `{ report }` |

### 4.3 WebSocket 消息协议

```jsonc
// 客户端 → 服务端 (用户回答)
{ "type": "answer", "content": "用户的回答内容..." }

// 服务端 → 客户端 (面试官提问)
{ "type": "question", "content": "面试官的问题...", "sequence": 3 }

// 服务端 → 客户端 (实时反馈)
{ "type": "feedback", "rating": "partial", "content": "反馈内容...", "follow_up": "追问..." }

// 服务端 → 客户端 (面试结束)
{ "type": "end", "report_id": "xxx" }

// 服务端 → 客户端 (流式输出)
{ "type": "stream", "content": "部分内容...", "done": false }
```

---

## 五、Python Agent API 设计

Python Agent 通过 FastAPI 对 Go 服务暴露以下接口：

### 5.1 接口列表

| 方法 | 路径 | 说明 | 请求体 | 响应 |
|---|---|---|---|---|
| POST | `/agent/resume/parse` | 解析简历文件 | `{ file_path, file_type }` | `{ raw_text, structured_data }` |
| POST | `/agent/resume/analyze` | 分析简历 | `{ raw_text, structured_data, target_jd? }` | `{ scores, suggestions, optimized_sections }` |
| POST | `/agent/interview/start` | 开始面试(获取第一个问题) | `{ resume_data, mode, target_company?, target_position? }` | `{ question, session_state }` |
| POST | `/agent/interview/answer` | 处理用户回答 | `{ session_state, answer }` | `{ feedback, next_question?, session_state }` |
| POST | `/agent/interview/report` | 生成面试报告 | `{ session_state, messages }` | `{ report }` |
| GET | `/agent/health` | 健康检查 | — | `{ status: "ok" }` |

### 5.2 通用模型接口设计

```python
# llm/base.py
from abc import ABC, abstractmethod
from pydantic import BaseModel

class LLMConfig(BaseModel):
    provider: str          # "openai" | "claude" | "deepseek" | "qwen"
    model: str             # 具体模型名
    api_key: str
    base_url: str | None = None
    temperature: float = 0.7
    max_tokens: int = 4096

class LLMProvider(ABC):
    """通用 LLM 提供商接口"""
    
    @abstractmethod
    async def chat(self, messages: list[dict], **kwargs) -> str:
        """普通对话"""
        ...
    
    @abstractmethod
    async def stream_chat(self, messages: list[dict], **kwargs):
        """流式对话"""
        ...

# llm/factory.py
class LLMFactory:
    """模型工厂 — 根据配置创建对应的 Provider"""
    
    @staticmethod
    def create(config: LLMConfig) -> LLMProvider:
        match config.provider:
            case "openai":   return OpenAIProvider(config)
            case "claude":   return ClaudeProvider(config)
            case "deepseek": return DeepSeekProvider(config)
            case "qwen":     return QwenProvider(config)
            case _:          raise ValueError(f"Unknown: {config.provider}")
```

---

## 六、LangGraph Agent 工作流设计

### 6.1 简历分析 Agent

```mermaid
graph TD
    A["START"] --> B["parse_resume"]
    B --> C["evaluate_completeness"]
    C --> D["evaluate_depth"]
    D --> E["evaluate_quantification"]
    E --> F["evaluate_keywords"]
    F --> G["evaluate_readability"]
    G --> H["generate_suggestions"]
    H --> I["generate_optimized"]
    I --> J["END"]
```

**状态定义 (State)**:
```python
class ResumeAnalysisState(TypedDict):
    raw_text: str                    # 原始文本
    structured_data: dict            # 结构化简历
    target_jd: str | None            # 目标 JD
    scores: dict                     # 各维度评分
    suggestions: list[dict]          # 逐段建议
    optimized_sections: list[dict]   # 优化后段落
```

### 6.2 面试官 Agent

```mermaid
graph TD
    A["START"] --> B["analyze_resume"]
    B --> C["generate_question"]
    C --> D["WAIT_FOR_ANSWER"]
    D --> E["evaluate_answer"]
    E --> F{"追问？"}
    F -->|"深入追问"| G["generate_followup"]
    G --> D
    F -->|"换题"| H{"达到题数？"}
    H -->|"否"| C
    H -->|"是"| I["generate_report"]
    I --> J["END"]
```

**状态定义 (State)**:
```python
class InterviewState(TypedDict):
    resume_data: dict                # 简历数据
    mode: str                        # 面试模式
    messages: list[dict]             # 对话历史
    current_topic: str               # 当前考察主题
    question_count: int              # 已出题数
    max_questions: int               # 最大题数
    difficulty: str                  # 当前难度
    scores: list[dict]               # 各题评分
    should_followup: bool            # 是否追问
    finished: bool                   # 是否结束
```

### 6.3 代码提炼 Agent (Phase 2)

```mermaid
graph TD
    A["START"] --> B["scan_project_structure"]
    B --> C["identify_tech_stack"]
    C --> D["analyze_core_modules"]
    D --> E["extract_highlights"]
    E --> F["extract_difficulties"]
    F --> G["format_as_STAR"]
    G --> H["suggest_metrics"]
    H --> I["generate_interview_prep"]
    I --> J["END"]
```

---

## 七、前端页面设计

### 7.1 页面路由

| 路由 | 页面 | Phase | 说明 |
|---|---|---|---|
| `/` | 首页/Dashboard | 1 | 导航入口 |
| `/resume/upload` | 简历上传 | 1 | 上传 + 预览 |
| `/resume/:id/analysis` | 简历分析结果 | 1 | 评分 + 建议 |
| `/interview/new` | 创建面试 | 1 | 选模式 + 配置 |
| `/interview/:id` | 面试对话 | 1 | 实时对话界面 |
| `/interview/:id/report` | 面试报告 | 1 | 评分 + 总结 |
| `/experience` | 面经浏览 | 3 | 面经列表 + 搜索 |
| `/experience/analysis` | 考点分析 | 3 | 图表可视化 |

### 7.2 核心组件

```
Layout              — 整体布局（侧边导航 + 顶栏 + 内容区）
ResumeUploader      — 拖拽上传，支持 PDF/Word/Markdown
ResumeScoreRadar    — 5 维雷达图 (ECharts)
SuggestionCard      — 单条优化建议卡片（原文 vs 优化后对比）
ChatWindow          — 面试对话窗口（支持流式输出）
MessageBubble       — 面试官/候选人消息气泡
FeedbackBadge       — 实时反馈标记（✅ ⚠️ ❌）
ReportDashboard     — 面试报告仪表盘（总分 + 各领域 + 建议）
```

---

## 八、Phase 1 MVP 实施顺序

按依赖关系排列，每一步可独立验证：

```mermaid
graph LR
    S1["① 项目脚手架"] --> S2["② 通用模型接口"]
    S2 --> S3["③ 简历解析器"]
    S3 --> S4["④ 简历上传 API + 前端"]
    S4 --> S5["⑤ 简历分析 Agent"]
    S5 --> S6["⑥ 分析结果展示"]
    S6 --> S7["⑦ 面试官 Agent"]
    S7 --> S8["⑧ 面试对话界面"]
    S8 --> S9["⑨ 面试总结报告"]
    S9 --> S10["⑩ Docker Compose 集成"]
```

| 步骤 | 涉及服务 | 关键文件 | 预估时间 |
|---|---|---|---|
| ① 脚手架 | 全部 | `docker-compose.yml`, 各服务入口 | 0.5 天 |
| ② 通用模型接口 | agent | `llm/base.py`, `llm/factory.py` | 0.5 天 |
| ③ 简历解析器 | agent | `parsers/*.py` | 0.5 天 |
| ④ 简历上传 | server + web | `handler/resume.go`, `ResumeUpload.tsx` | 1 天 |
| ⑤ 简历分析 Agent | agent | `agents/resume_analyzer.py` | 1 天 |
| ⑥ 分析结果展示 | web + server | `ResumeAnalysis.tsx`, `handler/resume.go` | 1 天 |
| ⑦ 面试官 Agent | agent | `agents/interviewer.py` | 1.5 天 |
| ⑧ 面试对话界面 | web + server | `Interview.tsx`, `ws/hub.go` | 1.5 天 |
| ⑨ 面试报告 | 全部 | `InterviewReport.tsx` | 1 天 |
| ⑩ Docker 集成 | 全部 | `docker-compose.yml`, Dockerfiles | 0.5 天 |

> [!TIP]
> **总预估：约 8-9 天完成 Phase 1 MVP**
