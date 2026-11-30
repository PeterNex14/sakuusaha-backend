# SakuUsaha Backend (Go API)

Independent Go 1.24 REST API & PostgreSQL 16 service for **SakuUsaha**.

> Product PRD, OpenSpec plans, and `contracts/openapi.yaml` live in the planning hub repo: [`PeterNex14/sakuusaha`](https://github.com/PeterNex14/sakuusaha).

## Quick Start

### Option A: Docker Compose (PostgreSQL 16 + API)
```bash
cp .env.example .env
# Edit .env with your local dev passwords/secrets
docker compose up --build
# Verify: curl http://127.0.0.1:8080/healthz
```

### Option B: Native Go (with Postgres in Docker)
```bash
cp .env.example .env
docker compose up -d postgres
go run ./cmd/api
```

## Checks & Tests
```bash
go vet ./...
go test -race -v ./...
```

## Workflow & Releases
- Standard GitHub Flow: short-lived feature branch → PR to `main`.
- Releases: clean Semantic Versioning via GitHub Releases (`v0.1.0`, `v0.2.0`, `v1.0.0`).
