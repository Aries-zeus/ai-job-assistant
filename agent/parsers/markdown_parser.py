"""Markdown 简历解析器"""

from parsers.pdf_parser import _structure_resume


async def parse_markdown(file_path: str) -> dict:
    """
    解析 Markdown 简历：
    1. 直接读取文件内容作为纯文本
    2. 用 LLM 结构化解析
    """
    with open(file_path, "r", encoding="utf-8") as f:
        raw_text = f.read().strip()

    if not raw_text:
        raise ValueError("Markdown 文件内容为空")

    structured_data = await _structure_resume(raw_text)

    return {
        "raw_text": raw_text,
        "structured_data": structured_data,
    }
