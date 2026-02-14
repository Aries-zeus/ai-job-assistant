"""API 数据模型 — Pydantic schemas，与设计文档 5.1 节对齐"""

from typing import Optional

from pydantic import BaseModel, Field


# ============ 简历解析 ============

class ResumeParseRequest(BaseModel):
    """简历解析请求"""
    file_path: str = Field(..., description="简历文件路径")
    file_type: str = Field(..., description="文件类型: pdf/docx/md")


class StructuredResume(BaseModel):
    """结构化简历数据"""
    basic_info: dict = Field(default_factory=dict, description="基本信息: 姓名/电话/邮箱等")
    education: list[dict] = Field(default_factory=list, description="教育经历")
    experience: list[dict] = Field(default_factory=list, description="工作经历")
    projects: list[dict] = Field(default_factory=list, description="项目经历")
    skills: list[str] = Field(default_factory=list, description="技能标签")


class ResumeParseResponse(BaseModel):
    """简历解析响应"""
    raw_text: str = Field(..., description="解析后纯文本")
    structured_data: dict = Field(default_factory=dict, description="结构化数据")


# ============ 简历分析 ============

class ResumeAnalyzeRequest(BaseModel):
    """简历分析请求"""
    raw_text: str = Field(..., description="简历纯文本")
    structured_data: dict = Field(default_factory=dict, description="结构化数据")
    target_jd: Optional[str] = Field(None, description="目标 JD (可选)")


class ResumeAnalyzeResponse(BaseModel):
    """简历分析响应"""
    scores: dict = Field(..., description="各维度评分")
    total_score: int = Field(..., description="总分 0-100")
    suggestions: list[dict] = Field(default_factory=list, description="逐段建议")
    optimized_sections: list[dict] = Field(default_factory=list, description="优化后段落")


# ============ 面试 ============

class InterviewStartRequest(BaseModel):
    """开始面试请求"""
    resume_data: dict = Field(..., description="简历数据")
    mode: str = Field(..., description="面试模式: resume_drill/baguwen/scenario/comprehensive")
    target_company: Optional[str] = Field(None, description="目标公司")
    target_position: Optional[str] = Field(None, description="目标岗位")


class InterviewStartResponse(BaseModel):
    """开始面试响应"""
    question: str = Field(..., description="第一个面试问题")
    session_state: dict = Field(default_factory=dict, description="Agent 内部状态")


class InterviewAnswerRequest(BaseModel):
    """面试回答请求"""
    session_state: dict = Field(..., description="Agent 内部状态")
    answer: str = Field(..., description="候选人回答")


class InterviewAnswerResponse(BaseModel):
    """面试回答响应"""
    feedback: dict = Field(default_factory=dict, description="对回答的反馈")
    next_question: Optional[str] = Field(None, description="下一个问题")
    session_state: dict = Field(default_factory=dict, description="更新后的 Agent 状态")
    finished: bool = Field(False, description="面试是否结束")


class InterviewReportRequest(BaseModel):
    """面试报告请求"""
    session_state: dict = Field(..., description="Agent 内部状态")
    messages: list[dict] = Field(..., description="完整对话记录")


class InterviewReportResponse(BaseModel):
    """面试报告响应"""
    overall_rating: str = Field(..., description="总评级 A/B/C/D/E")
    overall_score: int = Field(..., description="总分 0-100")
    domain_scores: dict = Field(default_factory=dict, description="各领域得分")
    weaknesses: list[dict] = Field(default_factory=list, description="薄弱环节")
    strengths: list[dict] = Field(default_factory=list, description="优势")
    recommendations: list[dict] = Field(default_factory=list, description="学习建议")
    summary: str = Field("", description="总结文字")
