# URL Shortener Microservices

A work-in-progress URL shortener built as a small polyglot microservice system. The project uses OpenAPI contracts to define service boundaries and experiments with Go, Java/Spring Boot, and Python services in one architecture.

> Status: active development. The shortener service, API gateway, analytics service scaffold, OpenAPI contract, and generated-client workflow are in progress.

## What This Project Demonstrates

- API contract design with OpenAPI
- A Go service for core URL-shortening behavior
- A Spring Boot API gateway that talks to generated clients
- A Python analytics service scaffold
- Dockerfiles for service-level deployment
- Separation between contracts, services, handlers, storage, and generated clients

## Services

| Service | Stack | Responsibility |
| --- | --- | --- |
| `api-gateway` | Java 17, Spring Boot | Public entrypoint and integration layer |
| `shortener-service` | Go | Creates and resolves short URLs |
| `analytics-service` | Python 3.12 | Analytics/event pipeline scaffold |

## Repository Layout

```text
.
|-- contracts/
|   `-- openapi/
|       `-- shortener.yaml          # Shortener API contract
|-- src/
|   |-- analytics-service/          # Python analytics service
|   |-- api-gateway/                # Spring Boot gateway
|   `-- shortener-service/          # Go shortener service
`-- openapitools.json
```

## Shortener API

The current OpenAPI contract defines:

| Method | Path | Purpose |
| --- | --- | --- |
| `POST` | `/shorten` | Create a short URL |
| `GET` | `/{shortCode}` | Resolve or fetch short URL details |

The contract lives at:

```text
contracts/openapi/shortener.yaml
```

## Local Development

Generate API clients from the OpenAPI contract:

```bash
npx --yes @openapitools/openapi-generator-cli generate \
  -i contracts/openapi/shortener.yaml \
  -g java \
  -o src/api-gateway/build/generated/openapi/shortener
```

Run the Go shortener service:

```bash
cd src/shortener-service
go run ./cmd/api
```

Run the Java API gateway:

```bash
cd src/api-gateway
./gradlew bootRun
```

On Windows PowerShell:

```powershell
cd src/api-gateway
.\gradlew.bat bootRun
```

Run the analytics service scaffold:

```bash
cd src/analytics-service
python -m venv .venv
.\.venv\Scripts\Activate.ps1
pip install -e .
```

## Current Focus

- Finish service-to-service wiring through the gateway
- Add persistent storage for short URLs
- Record redirect and click analytics
- Add Docker Compose for the full local system
- Expand tests around generated clients, handlers, and storage

## Why I Built This

URL shorteners are simple at the surface but useful for learning microservice boundaries: routing, generated clients, service contracts, persistence, redirects, observability, and analytics all show up quickly without requiring a huge domain model.
