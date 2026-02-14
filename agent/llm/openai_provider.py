"""OpenAI 兼容 Provider — 统一覆盖 OpenAI / DeepSeek / Qwen 等"""

import json
from typing import AsyncIterator

from openai import AsyncOpenAI

from llm.base import LLMConfig, LLMProvider


class OpenAIProvider(LLMProvider):
    """
    基于 OpenAI SDK 的通用 Provider。
    因为 DeepSeek / Qwen / 智谱等国产大模型均兼容 OpenAI 格式，
    只需通过 base_url 切换，一个 Provider 即可覆盖所有模型。
    """

    def __init__(self, config: LLMConfig):
        super().__init__(config)
        self.client = AsyncOpenAI(
            api_key=config.api_key,
            base_url=config.base_url,
        )

    async def chat(self, messages: list[dict], **kwargs) -> str:
        """普通对话"""
        response = await self.client.chat.completions.create(
            model=self.config.model,
            messages=messages,
            temperature=kwargs.get("temperature", self.config.temperature),
            max_tokens=kwargs.get("max_tokens", self.config.max_tokens),
        )
        return response.choices[0].message.content or ""

    async def stream_chat(self, messages: list[dict], **kwargs) -> AsyncIterator[str]:
        """流式对话"""
        stream = await self.client.chat.completions.create(
            model=self.config.model,
            messages=messages,
            temperature=kwargs.get("temperature", self.config.temperature),
            max_tokens=kwargs.get("max_tokens", self.config.max_tokens),
            stream=True,
        )
        async for chunk in stream:
            if chunk.choices[0].delta.content:
                yield chunk.choices[0].delta.content

    async def chat_json(self, messages: list[dict], **kwargs) -> dict:
        """JSON 模式对话，自动解析返回的 JSON"""
        response = await self.client.chat.completions.create(
            model=self.config.model,
            messages=messages,
            temperature=kwargs.get("temperature", self.config.temperature),
            max_tokens=kwargs.get("max_tokens", self.config.max_tokens),
            response_format={"type": "json_object"},
        )
        content = response.choices[0].message.content or "{}"
        try:
            return json.loads(content)
        except json.JSONDecodeError:
            # 如果模型返回非标准 JSON，尝试提取 JSON 块
            start = content.find("{")
            end = content.rfind("}") + 1
            if start >= 0 and end > start:
                return json.loads(content[start:end])
            return {"error": "Failed to parse JSON", "raw": content}
