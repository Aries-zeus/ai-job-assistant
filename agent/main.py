"""AI 求职助手 — Python Agent 入口"""

from contextlib import asynccontextmanager

from fastapi import FastAPI

from api.routes import router
from config import settings


@asynccontextmanager
async def lifespan(app: FastAPI):
    """应用生命周期管理"""
    # 启动时校验配置
    print(f"[启动] Agent 服务启动中...")
    print(f"[启动] LLM Provider: {settings.llm_provider}")
    print(f"[启动] LLM Model: {settings.llm_model}")
    print(f"[启动] LLM Base URL: {settings.llm_base_url}")

    if settings.llm_api_key == "sk-your-api-key-here":
        print("[警告] LLM API Key 未配置，请在 .env 中设置 LLM_API_KEY")

    yield
    print("[关闭] Agent 服务已停止")


app = FastAPI(
    title="AI 求职助手 Agent",
    description="简历分析 + 模拟面试 AI Agent 服务",
    version="0.1.0",
    lifespan=lifespan,
)

app.include_router(router, prefix="/agent")

if __name__ == "__main__":
    import uvicorn

    uvicorn.run(
        "main:app",
        host="0.0.0.0",
        port=int(settings.agent_port),
        reload=settings.server_env == "development",
    )
