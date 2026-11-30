# SakuUsaha Backend — Agent Rules

- **Planning & Source of Truth:** Product PRD, OpenSpec plans/specs, and `contracts/openapi.yaml` live in the sibling hub repo `../sakuusaha` (`PeterNex14/sakuusaha`). Always read `../sakuusaha/AGENTS.md` and `../sakuusaha/openspec/config.yaml` before implementing changes.
- **Collaboration:** Discuss one topic at a time and keep every PR small and focused on one concern.
- **Git & Releases:** Standard GitHub Flow (short-lived feature branch → PR to `main`, delete branch after merge). Versioning is handled via GitHub Releases on `main` (`v0.1.0`, `v0.2.0`, `v1.0.0`).
- **Verification before PR:** Run `go vet ./...` and `go test -race ./...` (plus `TEST_DATABASE_URL=...` when DB tests exist).
