"""LLM 工厂 — 根据配置创建对应的 Provider"""

from config import settings
from llm.base import LLMConfig, LLMProvider
from llm.openai_provider import OpenAIProvider

# 全局单例缓存
_provider_instance: LLMProvider | None = None


def get_llm_config() -> LLMConfig:
    """从全局配置构建 LLMConfig"""
    return LLMConfig(
        provider=settings.llm_provider,
        model=settings.llm_model,
        api_key=settings.llm_api_key,
        base_url=settings.llm_base_url,
        temperature=settings.llm_temperature,
        max_tokens=settings.llm_max_tokens,
    )


def create_provider(config: LLMConfig | None = None) -> LLMProvider:
    """
    创建 LLM Provider 实例。
    Phase 1 统一使用 OpenAIProvider（通过 base_url 切换厂商）。
    """
    if config is None:
        config = get_llm_config()

    # 所有兼容 OpenAI 格式的模型统一使用 OpenAIProvider
    return OpenAIProvider(config)


def get_provider() -> LLMProvider:
    """获取全局 LLM Provider 单例"""
    global _provider_instance
    if _provider_instance is None:
        _provider_instance = create_provider()
    return _provider_instance
