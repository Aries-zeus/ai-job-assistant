"""简历分析 Agent — LangGraph 工作流实现"""

import json
from typing import TypedDict

from llm.factory import get_provider
from prompts.resume_analysis import (
    SYSTEM_PROMPT,
    COMPLETENESS_PROMPT,
    DEPTH_PROMPT,
    QUANTIFICATION_PROMPT,
    KEYWORDS_PROMPT,
    READABILITY_PROMPT,
    SUGGESTIONS_PROMPT,
    OPTIMIZATION_PROMPT,
)


class ResumeAnalysisState(TypedDict):
    """简历分析状态"""
    raw_text: str
    structured_data: dict
    target_jd: str | None
    scores: dict
    suggestions: list[dict]
    optimized_sections: list[dict]


async def _evaluate_dimension(raw_text: str, prompt: str) -> dict:
    """通用评分维度调用"""
    llm = get_provider()
    messages = [
        {"role": "system", "content": SYSTEM_PROMPT},
        {"role": "user", "content": prompt + raw_text},
    ]
    try:
        return await llm.chat_json(messages)
    except Exception:
        content = await llm.chat(messages)
        try:
            start = content.find("{")
            end = content.rfind("}") + 1
            return json.loads(content[start:end])
        except (json.JSONDecodeError, ValueError):
            return {"score": 0, "reason": "评估失败"}


async def analyze_resume(
    raw_text: str,
    structured_data: dict,
    target_jd: str | None = None,
) -> dict:
    """
    简历分析主流程：
    1. 五维评分（完整度/深度/量化/关键词/可读性）
    2. 生成建议
    3. 生成优化段落
    """
    llm = get_provider()

    # ---- Step 1: 五维评分（并行调用提高效率）----
    import asyncio

    # 关键词 prompt 需要注入 JD 信息
    jd_section = ""
    if target_jd:
        jd_section = f"目标岗位 JD：\n{target_jd}\n\n请结合 JD 评估关键词匹配度。"
    else:
        jd_section = "（未提供目标 JD，请根据通用后端/前端开发岗位评估）"

    keywords_prompt = KEYWORDS_PROMPT.format(jd_section=jd_section)

    completeness_task = _evaluate_dimension(raw_text, COMPLETENESS_PROMPT)
    depth_task = _evaluate_dimension(raw_text, DEPTH_PROMPT)
    quantification_task = _evaluate_dimension(raw_text, QUANTIFICATION_PROMPT)
    keywords_task = _evaluate_dimension(raw_text, keywords_prompt)
    readability_task = _evaluate_dimension(raw_text, READABILITY_PROMPT)

    results = await asyncio.gather(
        completeness_task, depth_task, quantification_task,
        keywords_task, readability_task,
    )

    scores = {
        "completeness": results[0].get("score", 0),
        "depth": results[1].get("score", 0),
        "quantification": results[2].get("score", 0),
        "keywords": results[3].get("score", 0),
        "readability": results[4].get("score", 0),
    }

    # 总分 = 加权平均
    weights = {"completeness": 0.15, "depth": 0.30, "quantification": 0.20, "keywords": 0.15, "readability": 0.20}
    total_score = int(sum(scores[k] * weights[k] for k in scores))

    # ---- Step 2: 综合建议 ----
    scores_summary = "\n".join(
        f"- {k}: {v}/100 — {results[i].get('reason', '')}"
        for i, (k, v) in enumerate(scores.items())
    )
    suggestions_prompt = SUGGESTIONS_PROMPT.format(scores_summary=scores_summary)
    suggestions_result = await _evaluate_dimension(raw_text, suggestions_prompt)
    suggestions = suggestions_result.get("suggestions", [])

    # ---- Step 3: 优化段落 ----
    optimization_result = await _evaluate_dimension(raw_text, OPTIMIZATION_PROMPT)
    optimized_sections = optimization_result.get("optimized_sections", [])

    return {
        "scores": scores,
        "total_score": total_score,
        "suggestions": suggestions,
        "optimized_sections": optimized_sections,
    }
