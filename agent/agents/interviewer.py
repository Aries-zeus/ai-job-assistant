"""面试官 Agent — 面试状态机实现"""

import json
from typing import Optional

from llm.factory import get_provider
from prompts.interviewer import (
    SYSTEM_PROMPT,
    MODE_DESCRIPTIONS,
    FIRST_QUESTION_PROMPT,
    EVALUATE_ANSWER_PROMPT,
    FOLLOWUP_PROMPT,
    NEXT_QUESTION_PROMPT,
    REPORT_PROMPT,
)

# 默认最大题数
DEFAULT_MAX_QUESTIONS = 8


async def _llm_json(prompt: str, system: str = SYSTEM_PROMPT) -> dict:
    """调用 LLM 返回 JSON"""
    llm = get_provider()
    messages = [
        {"role": "system", "content": system},
        {"role": "user", "content": prompt},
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
            return {}


def _summarize_resume(resume_data: dict) -> str:
    """将简历数据转为文本摘要"""
    if "raw_text" in resume_data and resume_data["raw_text"]:
        return resume_data["raw_text"][:3000]  # 限制长度避免 token 超标
    return json.dumps(resume_data, ensure_ascii=False, indent=2)[:3000]


async def start_interview(
    resume_data: dict,
    mode: str,
    target_company: Optional[str] = None,
    target_position: Optional[str] = None,
) -> dict:
    """
    开始面试 — 分析简历并生成第一个问题。
    返回 { question, session_state }
    """
    resume_summary = _summarize_resume(resume_data)
    mode_desc = MODE_DESCRIPTIONS.get(mode, MODE_DESCRIPTIONS["comprehensive"])

    company_section = ""
    if target_company or target_position:
        company_section = f"目标公司: {target_company or '未指定'}\n目标岗位: {target_position or '未指定'}\n请根据该公司/岗位的面试风格调整提问。"

    prompt = FIRST_QUESTION_PROMPT.format(
        mode_description=mode_desc,
        company_section=company_section,
        resume_summary=resume_summary,
    )

    result = await _llm_json(prompt)

    session_state = {
        "mode": mode,
        "resume_summary": resume_summary,
        "target_company": target_company,
        "target_position": target_position,
        "question_count": 1,
        "max_questions": DEFAULT_MAX_QUESTIONS,
        "current_question": result.get("question", "请先做一个简单的自我介绍吧。"),
        "current_topic": result.get("topic", "自我介绍"),
        "current_difficulty": result.get("difficulty", "easy"),
        "expected_points": result.get("expected_points", []),
        "asked_topics": [result.get("topic", "自我介绍")],
        "scores": [],
        "followup_count": 0,
        "messages": [],
    }

    return {
        "question": session_state["current_question"],
        "session_state": session_state,
    }


async def handle_answer(
    session_state: dict,
    answer: str,
) -> dict:
    """
    处理候选人回答：评估 → 决定是否追问/换题/结束。
    返回 { feedback, next_question, session_state, finished }
    """
    # 1. 评估回答
    eval_prompt = EVALUATE_ANSWER_PROMPT.format(
        question=session_state["current_question"],
        topic=session_state["current_topic"],
        expected_points=json.dumps(session_state.get("expected_points", []), ensure_ascii=False),
        answer=answer,
    )
    evaluation = await _llm_json(eval_prompt)

    # 记录得分
    session_state["scores"].append({
        "topic": session_state["current_topic"],
        "score": evaluation.get("score", 50),
        "rating": evaluation.get("rating", "partial"),
    })

    # 保存消息历史
    session_state["messages"].append({"role": "interviewer", "content": session_state["current_question"]})
    session_state["messages"].append({"role": "candidate", "content": answer})

    feedback = {
        "rating": evaluation.get("rating", "partial"),
        "score": evaluation.get("score", 50),
        "content": evaluation.get("feedback", ""),
        "matched_points": evaluation.get("matched_points", []),
        "missed_points": evaluation.get("missed_points", []),
    }

    # 2. 决定下一步
    should_followup = evaluation.get("should_followup", False)
    max_followups = 2  # 每题最多追问 2 次

    if should_followup and session_state.get("followup_count", 0) < max_followups:
        # 追问
        followup = await _generate_followup(session_state, answer, evaluation)
        session_state["current_question"] = followup["question"]
        session_state["current_topic"] = followup.get("topic", session_state["current_topic"])
        session_state["current_difficulty"] = followup.get("difficulty", "medium")
        session_state["expected_points"] = followup.get("expected_points", [])
        session_state["followup_count"] = session_state.get("followup_count", 0) + 1

        return {
            "feedback": feedback,
            "next_question": followup["question"],
            "session_state": session_state,
            "finished": False,
        }

    # 重置追问计数
    session_state["followup_count"] = 0
    session_state["question_count"] = session_state.get("question_count", 1) + 1

    # 3. 检查是否达到最大题数
    if session_state["question_count"] > session_state.get("max_questions", DEFAULT_MAX_QUESTIONS):
        return {
            "feedback": feedback,
            "next_question": None,
            "session_state": session_state,
            "finished": True,
        }

    # 4. 生成下一题
    next_q = await _generate_next_question(session_state)
    session_state["current_question"] = next_q["question"]
    session_state["current_topic"] = next_q.get("topic", "")
    session_state["current_difficulty"] = next_q.get("difficulty", "medium")
    session_state["expected_points"] = next_q.get("expected_points", [])
    session_state["asked_topics"].append(next_q.get("topic", ""))

    return {
        "feedback": feedback,
        "next_question": next_q["question"],
        "session_state": session_state,
        "finished": False,
    }


async def _generate_followup(session_state: dict, answer: str, evaluation: dict) -> dict:
    """生成追问"""
    prompt = FOLLOWUP_PROMPT.format(
        question=session_state["current_question"],
        answer=answer,
        followup_reason=evaluation.get("followup_reason", "需要深入了解"),
    )
    result = await _llm_json(prompt)
    if not result.get("question"):
        result["question"] = "能再详细说明一下你刚才提到的这个点吗？"
    return result


async def _generate_next_question(session_state: dict) -> dict:
    """生成下一题"""
    mode_desc = MODE_DESCRIPTIONS.get(
        session_state.get("mode", "comprehensive"),
        MODE_DESCRIPTIONS["comprehensive"],
    )

    # 概括候选人表现
    avg_score = 0
    if session_state["scores"]:
        avg_score = sum(s["score"] for s in session_state["scores"]) / len(session_state["scores"])

    performance = f"平均得分: {avg_score:.0f}/100, 已答 {len(session_state['scores'])} 题"

    prompt = NEXT_QUESTION_PROMPT.format(
        mode_description=mode_desc,
        asked_topics=json.dumps(session_state.get("asked_topics", []), ensure_ascii=False),
        performance_summary=performance,
        resume_summary=session_state.get("resume_summary", ""),
    )
    result = await _llm_json(prompt)
    if not result.get("question"):
        result["question"] = "接下来我想问你一个技术问题，请讲讲你对分布式系统的理解。"
    return result


async def generate_report(
    session_state: dict,
    messages: list[dict],
) -> dict:
    """生成面试报告"""
    # 构造对话文本
    conversation = "\n".join(
        f"{'面试官' if m['role'] == 'interviewer' else '候选人'}: {m['content']}"
        for m in messages
    )

    prompt = REPORT_PROMPT.format(conversation=conversation)
    result = await _llm_json(prompt)

    # 设置默认值
    return {
        "overall_rating": result.get("overall_rating", "C"),
        "overall_score": result.get("overall_score", 60),
        "domain_scores": result.get("domain_scores", {}),
        "weaknesses": result.get("weaknesses", []),
        "strengths": result.get("strengths", []),
        "recommendations": result.get("recommendations", []),
        "summary": result.get("summary", "面试报告生成中..."),
    }
