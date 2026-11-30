# SakuUsaha Backend (Go API)

Independent Go 1.24 REST API & PostgreSQL 16 service for **SakuUsaha**.

> Product PRD, OpenSpec plans, and `contracts/openapi.yaml` live in the planning hub repo: [`PeterNex14/sakuusaha`](https://github.com/PeterNex14/sakuusaha).

## Quick Start

### Option A: Docker Compose (PostgreSQL 16 + API)
```bash
cp .env.example .env
# Edit .env with your local dev passwords/secrets
docker compose up --build
# Verify:
#   curl http://127.0.0.1:8080/healthz
#   curl http://127.0.0.1:8080/readyz
```

### Option B: Native Go (with Postgres in Docker)
```bash
cp .env.example .env
docker compose up -d postgres
make migrate-up
make run
```

## Database Migrations (Embedded `goose`)

SQL files in `migrations/` are embedded into `cmd/migrate` via `//go:embed`, so you always run migrations from the repo root (no `cd migrations` and no external `goose` install needed). `.env` is loaded automatically when `DATABASE_URL` is unset.

```bash
make migrate-list                # List all embedded SQL migrations
make migrate-list Q=pgcrypto     # Search migrations by keyword
make migrate-status              # Check applied vs. pending versions in Postgres
make migrate-up                  # Apply all pending migrations
make migrate-up-to V=1           # Migrate up to a specific version
make migrate-down                # Roll back the latest 1 migration
make migrate-down-to V=0         # Roll back down to version 0
make migrate-new NAME=users      # Create next numbered .sql template in migrations/
```

*(On Windows without `make`, run the equivalent `go run ./cmd/migrate -action=up` directly.)*

## Checks & Tests
```bash
make vet
make test
# With real PostgreSQL 16 integration tests:
TEST_DATABASE_URL="postgres://..." go test -race -v ./...
```

## Workflow & Releases
- Standard GitHub Flow: short-lived feature branch → PR to `main`.
- Releases: clean Semantic Versioning via GitHub Releases (`v0.1.0`, `v0.2.0`, `v1.0.0`).
