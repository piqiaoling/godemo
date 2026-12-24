"""TaskFlow 配置（pydantic-settings）。"""

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    app_name: str = "TaskFlow"
    addr: str = ":8080"
    jwt_secret: str = "taskflow-dev-secret-at-least-32-bytes-long"
    db_url: str = "sqlite://"
    token_ttl_hours: int = 24
    stats_cache_ttl: int = 5
    login_rate_per_second: int = 5

    model_config = SettingsConfigDict(env_prefix="taskflow_")


settings = Settings()
