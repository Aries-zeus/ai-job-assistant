"""API 路由 — FastAPI Router"""

from fastapi import APIRouter, HTTPException

from api.schemas import (
    InterviewAnswerRequest,
    InterviewAnswerResponse,
    InterviewReportRequest,
    InterviewReportResponse,
    InterviewStartRequest,
    InterviewStartResponse,
    ResumeAnalyzeRequest,
    ResumeAnalyzeResponse,
    ResumeParseRequest,
    ResumeParseResponse,
)
from agents.resume_analyzer import analyze_resume
from agents.interviewer import start_interview, handle_answer, generate_report
from parsers.pdf_parser import parse_pdf
from parsers.docx_parser import parse_docx
from parsers.markdown_parser import parse_markdown

router = APIRouter()


@router.get("/health")
async def health_check():
    """健康检查"""
    return {"status": "ok"}


@router.post("/resume/parse", response_model=ResumeParseResponse)
async def parse_resume(req: ResumeParseRequest):
    """解析简历文件 — 提取纯文本 + 结构化数据"""
    try:
        match req.file_type:
            case "pdf":
                result = await parse_pdf(req.file_path)
            case "docx":
                result = await parse_docx(req.file_path)
            case "md":
                result = await parse_markdown(req.file_path)
            case _:
                raise HTTPException(
                    status_code=400,
                    detail=f"不支持的文件类型: {req.file_type}"
                )
        return result
    except FileNotFoundError:
        raise HTTPException(status_code=404, detail="文件不存在")
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"解析失败: {str(e)}")


@router.post("/resume/analyze", response_model=ResumeAnalyzeResponse)
async def analyze_resume_endpoint(req: ResumeAnalyzeRequest):
    """分析简历 — 评分 + 建议 + 优化"""
    try:
        result = await analyze_resume(
            raw_text=req.raw_text,
            structured_data=req.structured_data,
            target_jd=req.target_jd,
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"分析失败: {str(e)}")


@router.post("/interview/start", response_model=InterviewStartResponse)
async def start_interview_endpoint(req: InterviewStartRequest):
    """开始面试 — 返回第一个面试问题"""
    try:
        result = await start_interview(
            resume_data=req.resume_data,
            mode=req.mode,
            target_company=req.target_company,
            target_position=req.target_position,
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"开始面试失败: {str(e)}")


@router.post("/interview/answer", response_model=InterviewAnswerResponse)
async def answer_interview_endpoint(req: InterviewAnswerRequest):
    """处理面试回答 — 评估 + 反馈 + 下一题"""
    try:
        result = await handle_answer(
            session_state=req.session_state,
            answer=req.answer,
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"处理回答失败: {str(e)}")


@router.post("/interview/report", response_model=InterviewReportResponse)
async def generate_report_endpoint(req: InterviewReportRequest):
    """生成面试报告"""
    try:
        result = await generate_report(
            session_state=req.session_state,
            messages=req.messages,
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"生成报告失败: {str(e)}")
