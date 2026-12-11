FROM python:3.12-slim
WORKDIR /app
COPY server.py openapi.mock.json ./
COPY data ./data
ENV PYTHONDONTWRITEBYTECODE=1 BIND=0.0.0.0 PORT=4010
USER 65534:65534
EXPOSE 4010
CMD ["python", "server.py"]
