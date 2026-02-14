"""全局配置 — 从 .env / 环境变量加载 (SSOT)"""

from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    """应用配置，统一从环境变量读取"""

    # PostgreSQL (Agent 不直连 DB，但保留以便日后扩展)
    postgres_host: str = "localhost"
    postgres_port: str = "5432"

    # Server 信息
    server_env: str = "development"
    agent_port: str = "8000"

    # LLM 配置
    llm_provider: str = "openai"
    llm_model: str = "gpt-4o-mini"
    llm_api_key: str = "sk-your-api-key-here"
    llm_base_url: str = "https://api.openai.com/v1"
    llm_temperature: float = 0.7
    llm_max_tokens: int = 4096

    # 文件上传
    upload_dir: str = "./uploads"

    model_config = {
        "env_file": "../.env",
        "env_file_encoding": "utf-8",
        "extra": "ignore",
    }


settings = Settings()
