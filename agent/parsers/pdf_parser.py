"""PDF 简历解析器"""

import json

from PyPDF2 import PdfReader

from llm.factory import get_provider


async def parse_pdf(file_path: str) -> dict:
    """
    解析 PDF 简历：
    1. 用 PyPDF2 提取纯文本
    2. 用 LLM 结构化解析
    """
    # 提取纯文本
    reader = PdfReader(file_path)
    raw_text = ""
    for page in reader.pages:
        text = page.extract_text()
        if text:
            raw_text += text + "\n"

    raw_text = raw_text.strip()
    if not raw_text:
        raise ValueError("PDF 文件无法提取文本内容")

    # LLM 结构化解析
    structured_data = await _structure_resume(raw_text)

    return {
        "raw_text": raw_text,
        "structured_data": structured_data,
    }


async def _structure_resume(raw_text: str) -> dict:
    """使用 LLM 将纯文本简历结构化"""
    llm = get_provider()

    messages = [
        {
            "role": "system",
            "content": (
                "你是一个专业的简历解析助手。请将以下简历文本解析为 JSON 格式。\n"
                "返回格式：\n"
                "{\n"
                '  "basic_info": {"name": "", "phone": "", "email": "", "location": ""},\n'
                '  "education": [{"school": "", "degree": "", "major": "", "start_date": "", "end_date": ""}],\n'
                '  "experience": [{"company": "", "position": "", "start_date": "", "end_date": "", "description": ""}],\n'
                '  "projects": [{"name": "", "role": "", "tech_stack": [], "description": "", "highlights": []}],\n'
                '  "skills": ["技能1", "技能2"]\n'
                "}\n"
                "请仔细提取所有信息，保持原文数据的准确性。"
            ),
        },
        {"role": "user", "content": raw_text},
    ]

    try:
        result = await llm.chat_json(messages)
        return result
    except Exception:
        # 如果 JSON 模式失败则回退到普通模式
        content = await llm.chat(messages)
        try:
            start = content.find("{")
            end = content.rfind("}") + 1
            return json.loads(content[start:end])
        except (json.JSONDecodeError, ValueError):
            return {"raw_text": raw_text, "parse_error": "结构化解析失败"}
