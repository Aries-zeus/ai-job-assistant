"""通用 LLM 提供商接口"""

from abc import ABC, abstractmethod
from dataclasses import dataclass
from typing import AsyncIterator


@dataclass
class LLMConfig:
    """LLM 配置"""
    provider: str       # openai / claude / deepseek / qwen
    model: str          # 具体模型名
    api_key: str
    base_url: str | None = None
    temperature: float = 0.7
    max_tokens: int = 4096


class LLMProvider(ABC):
    """通用 LLM 提供商抽象基类"""

    def __init__(self, config: LLMConfig):
        self.config = config

    @abstractmethod
    async def chat(self, messages: list[dict], **kwargs) -> str:
        """普通对话，返回完整回复"""
        ...

    @abstractmethod
    async def stream_chat(self, messages: list[dict], **kwargs) -> AsyncIterator[str]:
        """流式对话，逐步返回内容片段"""
        ...

    @abstractmethod
    async def chat_json(self, messages: list[dict], **kwargs) -> dict:
        """JSON 模式对话，返回 JSON 对象"""
        ...
