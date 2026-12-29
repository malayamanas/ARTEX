# Track 1 · Lane 1B — Clean-room replay as a configurable setting — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans (inline). Steps use checkbox syntax.

**Goal:** Make clean-room / deterministic replay configurable via a `clean_room_retest` setting (`off | high_critical | all`, default **off**) instead of only the `ARTEX_CLEAN_ROOM_RETEST` env flag, so an operator can enable it fleet-wide without an env var — with **no silent change to shipped default behavior**.

**Architecture:** Additive over the existing clean-room machinery (`server/clean_room.go`). A new `cleanRoomMode()` resolves the mode from the setting, falling back to the env flag (truthy → `high_critical`) for back-compat, else `off`. `recordReportVerification` gates on `mode != off`; the `decide` severity check honours the mode (`high_critical` = high/critical only, as today; `all` = every severity). `cleanRoomEnabled()` (env reader) is kept for the fallback and existing tests. Classes are NOT widened in this lane (race/blind/stored/OOB stay excluded).

**Tech Stack:** Go (`server`, `db`), Next.js/TS (`web/`), Postgres.

**Spec:** `_dev/artex-umbrella-enhancement-plan.md` Lane 1B (§7; default `off` per Appendix A.1).

## Global Constraints

- Tests `-p 1`; PG tests skip without `ARTEX_PG_DSN`. gofmt/vet/build clean; `go mod tidy -diff` clean.
- Web: new `test:*` ⇒ matching CI step; run under Node 22 (local Node 20 can't strip TS).
- No migration (reuses the generic `settings` key-value table).
- Preserve every trust boundary; the setting only widens/narrows WHO gets the already-bounded replay, never what it checks.
- Back-compat: `ARTEX_CLEAN_ROOM_RETEST=1` with no setting must behave exactly as today (high/critical held).
- Per-phase gate (Task 5): `docker compose build artex` + suites before merge.

## Review Focus

- Setting overrides env: `clean_room_retest=off` with `ARTEX_CLEAN_ROOM_RETEST=on` must disable (setting wins). → Task 1 test.
- Unset/invalid setting + env on ⇒ `high_critical` (today's behavior). → Task 1 test.
- `all` mode holds a low/medium-severity verified finding that `high_critical` would pass straight to verified. → Task 1 test (or ledgered if harness-heavy).
- Invalid PUT value (`clean_room_retest:"maybe"`) ⇒ 400, nothing stored. → Task 2 test.
- GET reflects the stored value / default `off`. → Task 2 test.

---

### Task 1: `cleanRoomMode()` + mode-aware gating

**Files:** Modify `server/clean_room.go`. Test: `server/clean_room_mode_test.go`.

**Interfaces:**
- Produces: `const settingCleanRoomRetest = "clean_room_retest"`; `const (cleanRoomModeOff="off"; cleanRoomModeHighCritical="high_critical"; cleanRoomModeAll="all")`; `func cleanRoomMode(pg *db.DB) string` — setting value if one of the three; else `cleanRoomEnabled()`→`high_critical`; else `off`. `func validCleanRoomMode(s string) bool`.
- Consumes (unchanged): `cleanRoomEnabled()` (env), `db.GetSetting`.

- [ ] **Step 1: failing test** `TestCleanRoomMode` (DB): matrix over (setting, env) → expected mode: {unset,unset}→off; {unset,"on"}→high_critical; {"off","on"}→off; {"all",unset}→all; {"high_critical",unset}→high_critical; {"bogus","on"}→high_critical; {"bogus",unset}→off. Use `t.Setenv` + `d.SetSetting`.
- [ ] **Step 2:** `go test -p 1 ./server -run TestCleanRoomMode` → FAIL (undefined).
- [ ] **Step 3:** implement `cleanRoomMode`/`validCleanRoomMode`/consts; in `recordReportVerification` replace `cleanRoomEnabled()` with `mode := cleanRoomMode(s.m.pg); ... mode != cleanRoomModeOff`; pass `mode` into `decide`; in `decide` change the severity skip to: `if mode == cleanRoomModeHighCritical && severity != "high" && severity != "critical" { return status, note, nil }` (mode `all` falls through to the clean-room hold for any severity).
- [ ] **Step 4:** `go test -p 1 ./server -run 'TestCleanRoomMode|CleanRoom'` → PASS (existing clean-room tests, which set env=on, still green: env→high_critical).
- [ ] **Step 5:** commit `feat(clean-room): configurable clean_room_retest mode (off|high_critical|all, default off)`.

### Task 2: settings GET/PUT for `clean_room_retest`

**Files:** Modify `server/server.go` (settings GET map ~5020; `putSettings` req struct + validation + values write). Test: `server/clean_room_setting_api_test.go` (or extend an existing settings test).

**Interfaces:** Consumes Task 1's `settingCleanRoomRetest` + `validCleanRoomMode`.

- [ ] **Step 1: failing test** `TestCleanRoomRetestSettingAPI`: `GET /api/settings` → `clean_room_retest` present, default `"off"`; `PUT {"clean_room_retest":"all"}` → 200, GET shows `all`; `PUT {"clean_room_retest":"maybe"}` → 400 and GET still `all` (nothing stored).
- [ ] **Step 2:** run → FAIL.
- [ ] **Step 3:** add `"clean_room_retest": cleanRoomMode(s.m.pg)` to the GET map; add `CleanRoomRetest *string json:"clean_room_retest"` to the PUT struct; validate with `validCleanRoomMode` before any write (400 on bad); `values[settingCleanRoomRetest] = *req.CleanRoomRetest` in the write block.
- [ ] **Step 4:** run → PASS.
- [ ] **Step 5:** commit `feat(settings): expose clean_room_retest in the settings API`.

### Task 3: web settings control

**Files:** `web/src/app/(main)/system/settings/...` page + its `_state` reducer + `web/src/lib/types.ts` (settings shape). Test: the settings reducer test (add a case); register/CI if a new `test:*`.

**Interfaces:** reads/writes `clean_room_retest: "off"|"high_critical"|"all"`.

- [ ] **Step 1: failing reducer test** asserting a `clean_room_retest` change flows through `settingsLoaded`/the change action.
- [ ] **Step 2:** run under Node 22 (docker) → FAIL.
- [ ] **Step 3:** add the field to the settings type + reducer + a `<Select>` control (off / high&nbsp;+&nbsp;critical / all) on the settings page, mirroring an existing enum setting (e.g. noise profile). No purple.
- [ ] **Step 4:** `tsc --noEmit` + the reducer test green under Node 22; add CI step if a new script.
- [ ] **Step 5:** commit `feat(web): clean_room_retest setting control`.

### Task 4: docs
- [ ] Update `docs/finding-proof-status.md` (or a clean-room note): replay is now a `clean_room_retest` setting (off default; env still honored as fallback). Commit.

### Task 5: lane gate + merge
- [ ] gofmt/vet/build clean; `go test -p 1 ./db ./server ./agent` (Lane-1B + regression; note pre-existing env failures); web tsc+tests under Node 22; `docker compose build artex`.
- [ ] Fresh whole-branch review; fix Critical/Important; then fast-forward `main`, push `origin main`, delete branch (sole-dev policy).

## Self-review
- Spec coverage: §7 Lane 1B (configurable setting, default off, class set unchanged) → Tasks 1–3. ✔
- Back-compat pinned by Task 1's {unset,"on"}→high_critical case + existing clean-room tests. ✔
- Review Focus items map to Task 1/2 tests (the `all` low-severity behavioral case may be ledgered if the clean-room hold harness is too heavy to drive directly — the mode resolution + decide code change are small and covered by the matrix + existing high_critical tests).
