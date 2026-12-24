# docker build -f stage08-capstone/py/taskflow/Dockerfile -t taskflow-py .
FROM python:3.12-slim
WORKDIR /app
COPY pyproject.toml uv.lock ./
RUN pip install --no-cache-dir uv && uv sync --frozen --no-dev
COPY . .
ENV PYTHONPATH=/app/stage08-capstone/py
ENV TASKFLOW_ADDR=:8080
ENV TASKFLOW_DB_URL=sqlite:////app/data/taskflow.db
RUN mkdir -p /app/data
EXPOSE 8080
CMD ["uv", "run", "uvicorn", "taskflow.app.main:app", "--host", "0.0.0.0", "--port", "8080", "--workers", "4"]
