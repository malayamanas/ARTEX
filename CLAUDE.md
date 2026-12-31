# ARTEX maintainer guide

**Read this file in full before modifying code anywhere under this root.** This includes scripts, tests, migrations and deployment configuration. Re-read it after a context reset. Update the guide when a change makes its instructions obsolete.

## Before editing

1. Identify the requested behavior, what must stay unchanged and how to verify both. Check for more specific instructions in the affected directory. Preserve unrelated local changes.
2. Read [CONTRIBUTING.md](CONTRIBUTING.md) and the relevant sections of [the architecture guide](docs/ARCHITECTURE.md). Confirm details against current source and adjacent tests. The Go module is `github.com/Autumn-27/artex`. Older documentation, the web package and `PURPLESPIDER_*` settings retain PurpleSpider names. Preserve those interfaces unless the task explicitly changes them.
3. Locate the implementation with `graft ask "<task>" --source`. Before changing a symbol, inspect `graft callers <symbol>` and use `--depth all` for refactors. Check string-based routes, configuration keys, SQL and web consumers separately. If the index is unavailable or stale, search the working tree directly.
4. Follow the active workspace's Beads workflow. Check `bd ready`, claim the relevant issue or create and claim one, then close it after verification. Report database errors and leave tracker migrations to a separate maintenance task.

## Where to start

| Change | Files and relationships to inspect |
| --- | --- |
| Startup and configuration | `cmd/purplespider/main.go` handles startup flags, environment handling and service wiring. Compare `config/`, `config.example.json` and relevant deployment settings. Other commands under `cmd/` build separate executables. |
| HTTP and task state | Start at `server/routes.go`, follow the handler and check `server/manager.go` for shared state. For API changes, compare the response with `web/src/lib/api.ts`, `api-fetch.ts` in that directory, query consumers and mocks. |
| Web interface | Routes live in `web/src/app/`, shared UI in `web/src/components/`, client state in `web/src/stores/` and translations in `web/src/i18n/`. Check loading, empty, error and success states when changing a view. |
| Runtime and model integration | Review `agent/` alongside the controlling server code. Check `llmpool/` and `llmpolicy/` for model changes. Keep provider support generic and follow the compatibility rules in CONTRIBUTING.md. |
| Persistence and retention | PostgreSQL stores the asset and exploration graphs. Findings link to assets through `db/finding_assets.go`. Traffic snapshots have a separate archive path through `db/finding_traffic_archive.go` and `traffic/archive.go`. Check both references and archived data when changing retention. |
| Optional services | For JEPA, check both the Go integration in `jepa/` and Python service in `jepa_service/` against [docs/jepa.md](docs/jepa.md). Check the matching Dockerfile and Compose overlay when changing service configuration. |

## Rules that protect existing installations

- Read the package comment in `db/db.go` and the migration section of the architecture guide before schema work. Startup runs the idempotent base `db/schema.sql`, then pending migrations. Add new DDL in a unique lowercase file under `db/migrations/` and declare prerequisites in leading comments. Never edit a published migration. A checksum mismatch prevents startup. Test fresh initialization and upgrade on disposable databases.
- Preserve authorization, task isolation, redaction and network restrictions. Consult [the sandbox guide](docs/SANDBOX.md) and [operations guide](docs/OPS.md) for boundary changes. Use synthetic fixtures. Keep secrets, real traffic and private task data out of logs, tests and documentation. Follow [SECURITY.md](SECURITY.md) for private reporting.
- Keep changes focused. Isolate database, security and concurrency changes for review. Leave `CHANGELOG.md` to release maintainers. Edit source files directly and regenerate derived outputs through their documented tools.

## Verify before handing off

Run the smallest relevant check first, then expand according to impact. Run commands from the repository root unless indicated otherwise.

- **Go** — Use the version specified in `go.mod`. Format changed Go files with `gofmt`. Run the affected package tests, for example `go test ./db` for database work. For broad changes run `go vet ./...` and `go test -p 2 ./...`. Check [CI](.github/workflows/ci.yml) for race settings and [test isolation](docs/go-test-isolation.md) for repeatable transport tests.
- **Web** — Use Node 22. Run `bash scripts/verify.sh --web-only --keep-going` for TypeScript and web tests. Append `--full` for Biome and static export. For new `test:*` scripts, add the corresponding CI step and run `bash scripts/test-verify.sh`. Verify visible changes in the affected view.
- **Cross-component changes** — Check both sides of the interface, including failure behavior and compatibility with existing data. Consult the relevant service documentation for additional tests.
- **Handoff** — Summarize the behavior change, checks run and results. Identify skipped checks, blockers and any migration or deployment steps. Distinguish a skipped integration test from a passing one.
