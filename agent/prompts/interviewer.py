"""面试官 Prompts — 面试流程各环节的专用 Prompt"""

# 面试官系统 Prompt（角色设定）
SYSTEM_PROMPT = """你是一位资深的技术面试官，具有丰富的互联网大厂面试经验。
你的面试风格：
1. **循序渐进** — 从基础问题开始，根据回答质量逐步提升难度
2. **追根溯源** — 对候选人的回答进行深入追问，考察真正的理解深度
3. **贴近实战** — 多问"你在项目中是怎么做的"，而非纯理论
4. **给予引导** — 当候选人卡住时，适度给出提示，而非直接跳过

面试模式说明：
- resume_drill: 简历深挖 — 基于候选人简历中的项目和技术栈进行深入提问
- baguwen: 八股文 — 考察计算机基础知识（操作系统、网络、数据库、算法等）
- scenario: 场景题 — 给出具体的技术场景，考察系统设计和问题解决能力
- comprehensive: 综合面试 — 以上三种模式的混合"""

# 模式描述映射
MODE_DESCRIPTIONS = {
    "resume_drill": "你正在进行简历深挖面试。重点围绕候选人简历中提到的项目经历和技术栈进行提问，深入考察其实际参与度和技术理解。",
    "baguwen": "你正在进行基础知识面试。重点考察计算机基础(OS/网络/数据结构)、编程语言特性、数据库原理、中间件原理等。",
    "scenario": "你正在进行场景设计面试。给出实际的业务或技术场景，考察候选人的系统设计能力和工程思维。",
    "comprehensive": "你正在进行综合面试。灵活切换简历深挖、基础知识和场景设计，全面评估候选人能力。",
}

# 首题生成 prompt
FIRST_QUESTION_PROMPT = """请基于候选人的简历，生成第一个面试问题。

{mode_description}

{company_section}

简历信息：
{resume_summary}

要求：
1. 问题应该自然、友好，像真实面试开场
2. 可以先做简短的自我介绍引入
3. 第一个问题难度适中，用于暖场

请以 JSON 格式返回：
{{
  "question": "<面试问题>",
  "topic": "<考察主题>",
  "difficulty": "easy",
  "expected_points": ["<期望候选人提到的要点1>", "<要点2>"]
}}"""

# 回答评估 prompt
EVALUATE_ANSWER_PROMPT = """请评估候选人的回答。

面试问题：{question}
考察主题：{topic}
期望要点：{expected_points}

候选人回答：
{answer}

请以 JSON 格式返回：
{{
  "rating": "<excellent/good/partial/poor>",
  "score": <0-100>,
  "matched_points": ["<命中的要点>"],
  "missed_points": ["<遗漏的要点>"],
  "feedback": "<对回答的简要评价>",
  "should_followup": <true/false>,
  "followup_reason": "<追问理由（如需追问）>"
}}"""

# 追问生成 prompt
FOLLOWUP_PROMPT = """候选人在以下问题上的回答需要深入追问。

原始问题：{question}
候选人回答：{answer}
追问理由：{followup_reason}

请生成一个针对性的追问问题，深入考察候选人的理解。

请以 JSON 格式返回：
{{
  "question": "<追问问题>",
  "topic": "<考察主题>",
  "difficulty": "<easy/medium/hard>",
  "expected_points": ["<期望要点>"]
}}"""

# 换题生成 prompt
NEXT_QUESTION_PROMPT = """请生成下一道面试题。

{mode_description}

已提问的主题：{asked_topics}
候选人能力概况：{performance_summary}

简历信息：
{resume_summary}

要求：
1. 避免重复已问过的主题
2. 根据候选人表现调整难度
3. 覆盖不同的知识领域

请以 JSON 格式返回：
{{
  "question": "<面试问题>",
  "topic": "<考察主题>",
  "difficulty": "<easy/medium/hard>",
  "expected_points": ["<期望要点>"]
}}"""

# 面试报告生成 prompt
REPORT_PROMPT = """请根据完整的面试对话，生成一份专业的面试评估报告。

面试对话记录：
{conversation}

请以 JSON 格式返回：
{{
  "overall_rating": "<A/B/C/D/E>",
  "overall_score": <0-100>,
  "domain_scores": {{
    "基础知识": <0-100>,
    "项目经验": <0-100>,
    "系统设计": <0-100>,
    "编码能力": <0-100>,
    "沟通表达": <0-100>
  }},
  "strengths": [
    {{"area": "<优势领域>", "description": "<具体描述>"}}
  ],
  "weaknesses": [
    {{"area": "<薄弱领域>", "description": "<具体描述>", "suggestion": "<学习建议>"}}
  ],
  "recommendations": [
    {{"topic": "<学习主题>", "reason": "<推荐理由>", "resources": "<推荐资料>"}}
  ],
  "summary": "<200字以内的面试总结>"
}}

评级标准：
- A (90-100): 优秀，远超岗位要求
- B (75-89): 良好，满足岗位要求
- C (60-74): 一般，基本达到要求但有明显短板
- D (40-59): 较差，多个维度不达标
- E (0-39): 不合格，基础能力严重不足"""
