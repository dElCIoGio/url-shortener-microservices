# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS shortener-client
WORKDIR /workspace

RUN apt-get update \
    && apt-get install -y --no-install-recommends openjdk-17-jre-headless \
    && rm -rf /var/lib/apt/lists/*

COPY openapitools.json ./
COPY contracts/openapi/shortener.yaml contracts/openapi/shortener.yaml

RUN npx --yes @openapitools/openapi-generator-cli@2.13.5 generate \
    -i contracts/openapi/shortener.yaml \
    -g python \
    -o packages/python/shortener-client \
    --additional-properties "packageName=shortener_client,projectName=shortener-client,licenseInfo=MIT"

FROM python:3.12-slim AS runtime

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1

WORKDIR /app

COPY --from=shortener-client /workspace/packages/python/shortener-client /packages/python/shortener-client
RUN python -m pip install --upgrade pip \
    && python -m pip install \
        fastapi \
        "uvicorn[standard]" \
        /packages/python/shortener-client

COPY src/analytics-service/ ./

EXPOSE 8000

CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
