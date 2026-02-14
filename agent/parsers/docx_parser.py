"""DOCX 简历解析器"""

import json

from docx import Document

from llm.factory import get_provider


async def parse_docx(file_path: str) -> dict:
    """
    解析 DOCX 简历：
    1. 用 python-docx 提取纯文本
    2. 用 LLM 结构化解析
    """
    doc = Document(file_path)
    paragraphs = [p.text.strip() for p in doc.paragraphs if p.text.strip()]
    raw_text = "\n".join(paragraphs)

    if not raw_text:
        raise ValueError("DOCX 文件无文本内容")

    # 同时提取表格内容（部分简历用表格排版）
    for table in doc.tables:
        for row in table.rows:
            row_text = " | ".join(cell.text.strip() for cell in row.cells if cell.text.strip())
            if row_text:
                raw_text += "\n" + row_text

    # LLM 结构化解析（复用 PDF 解析器的逻辑）
    from parsers.pdf_parser import _structure_resume  # 共享结构化逻辑
    structured_data = await _structure_resume(raw_text)

    return {
        "raw_text": raw_text,
        "structured_data": structured_data,
    }
