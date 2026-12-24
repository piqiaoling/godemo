# 构建上下文为仓库根目录：docker build -f stage07-microservice/py/s07_deploy/Dockerfile -t godemo-fastapi .
FROM python:3.12-slim
WORKDIR /app
COPY pyproject.toml uv.lock ./
RUN pip install --no-cache-dir uv && uv sync --frozen --no-dev
COPY . .
ENV PYTHONPATH=/app/stage05-web/py
EXPOSE 8080
# 多 worker 启动：每个进程独立持有 GIL，利用多核
CMD ["uv", "run", "uvicorn", "s05_app.main:app", "--host", "0.0.0.0", "--port", "8080", "--workers", "4"]
