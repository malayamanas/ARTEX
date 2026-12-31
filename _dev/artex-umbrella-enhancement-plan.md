# ARTEX Umbrella Enhancement Plan

**A single, phased feature roadmap for the ARTEX engine, consolidated from four source planning
documents, expressed as enhancements to this codebase (Go + Next.js + Python tooling).**

---

## 0. Status and how to read this

- **Status:** DESIGN. Nothing built. This is the design doc that gates implementation.
- **Date:** 2026-12-28. Current-state claims audited against the live checkout on this date.
- **Derivation:** consolidated from four planning docs in `_dev/`
  (`enhancement-plan-openhack.md`, `defensum-external-exposure-plan.txt`,
  `virtus-redteam-module-plan.txt`, `defensum-v2-umbrella-plan.txt`). Three of those four target a
  *separate* platform; this document keeps only their **features**, re-expressed for ARTEX.
- **Product names are stripped.** Source docs named several products/forks. None of those names
  appear here as capabilities; each is reduced to the generic feature it describes:
  - a competitor AI-pentester / an upstream fork → "the engine" / ARTEX itself
  - a CTEM/exposure-management product → "exposure management"
  - an adversary-emulation module → "validation / adversary-emulation"
  - a GRC product and its reference model → "GRC reference concepts" (clean-room, concepts only)
- **Scope reality:** the source umbrella estimates its own full programme at ~79–87 engineer-weeks.
  This is a multi-quarter roadmap, not a single change. It is implemented **incrementally, one
  track at a time, with a checkpoint between tracks.** Track 1 is specified to build-ready depth;
  Tracks 2–5 are documented at roadmap depth and re-specified (with their own current-state audit)
  before each is built.
- **First track to build:** Track 1 — *Finding trust & evidence* — using the **"Unify & fill
  gaps"** approach (section 4). Chosen because the audit (section 5) shows ARTEX already has most
  of the trust machinery; the work is unification + targeted gap-filling, not greenfield.

---

## 1. Intent and why

ARTEX is an autonomous pentest engine whose differentiator is **findings that keep their
receipts** — every finding bound to the asset and the captured request/response that prove it. The
source documents, taken together, describe a progression from "an engine that finds things" to "a
governed security *practice*": findings you can *trust* (proven by replay), tested *systematically*
(authorization matrices, grey-box context), run *safely* under explicit authority, extended to
*discover* unknown exposure, and rolled up into *governance* a security owner can defend.

The immediate why: the source material identifies a concrete trust defect — a finding can be
reported `confirmed` and a goal `proven` through gates that **do not consult the engine's own
verification state**, so a low-severity issue can be summarized as a confirmed exploit. Track 1
closes that gap first because trust is the foundation everything else rests on (you cannot measure,
chain, export, or govern findings you cannot trust).

## 2. Goals, non-goals, anti-goals

**Goals**
- One coherent, auditable **"proven" concept** that gates `confirmed` disposition and `prove_goal`,
  reusing ARTEX's existing verification/replay/retest machinery.
- First-class, **stored vulnerability chains** (the one genuine greenfield gap in Track 1).
- A **remediation hand-off** path (ready-to-paste prompt + an MCP tool a coding agent can pull).
- A **benchmark** that produces a named, reproducible **proven-recall** number and runs scored in
  CI/nightly.
- A documented, phased umbrella covering the remaining tracks so later work has a home.

**Non-goals (for Track 1; may become later tracks)**
- Stored **executable PoC scripts** run as arbitrary code (explicitly deferred — see anti-goals).
- Grey-box source ingestion, authorization-matrix testing, EASM discovery, GRC — these are
  Tracks 2–5, documented here but not built in Track 1.
- Renaming ARTEX into a different product or adopting any source product's branding.

**Anti-goals (would make this a failure even if it "worked")**
- Weakening any ARTEX trust boundary (section 3). A "proven" feature that relaxes the command,
  URL, secret, or approval boundaries is a net loss.
- Introducing **arbitrary-code execution** of attacker-shaped PoC scripts on the host. Recorded-
  traffic replay already covers the safe deterministic case; executable PoCs wait for a hardened
  sandbox track and an explicit decision.
- A benchmark that over-claims (self-graded single-judge, mention-based recall). The number must be
  proof-gated and honest, or it is worse than none.
- Large, unreviewable PRs. This repo reviews security/DB/concurrency changes line-by-line.

## 3. Constraints (ARTEX invariants every track must preserve)

From `CLAUDE.md` and `docs/ARCHITECTURE.md`:

- **Trust boundaries are load-bearing** and must not be weakened: untrusted-output framing;
  argv-prefix command gate; dial-time URL pinning (`PinnedDialer`/`RedirectCheck`); AES-GCM secret
  sealing with per-column AAD; every approval recorded with approver/source/decision.
- **Two-graph model:** asset graph (what exists) + exploration graph (what was tried). New facts go
  in as exploration nodes; new finding relationships stay inside that model.
- **Migrations are immutable, fix-forward.** New `db/migrations/<lower_case>.sql`; independent
  changes work in either order; declare `-- depends-on:` prerequisites.
- **Tests run `-p 1`** (shared Postgres); PG tests skip without `ARTEX_PG_DSN`. `gofmt`,
  `go vet`, `go mod tidy -diff` clean; web adds a matching `test:*`/CI step.
- **Provider-generic.** No vendor-specific endpoints/env/branding; any OpenAI-/Anthropic-compatible
  endpoint via a model profile.
- **Small, focused PRs.** Each build lane below is sized to be one reviewable PR (or a short series).

## 4. Approaches considered (Track 1) and the decision

Three real ways to shape Track 1 were weighed against the audit (section 5):

- **A — Unify & fill gaps (CHOSEN).** Reuse the existing verification/clean-room/retest machinery.
  Unify the trust gates so `confirmed`/`prove_goal` flow through one "proven" concept; promote
  clean-room replay toward a standard step; add first-class chains, a remediation export, and
  benchmark completion. Treat executable-PoC scripts as a non-goal. *Trade-off:* does not match the
  source text's literal "emit and run an executable PoC"; accepts recorded-traffic replay as the
  proof mechanism. *Why chosen:* most codebase-native, lowest risk, directly fixes the real trust
  defect, each piece an independently reviewable PR, no dependency on the deferred sandbox track.
- **B — Add executable-PoC artifacts.** A plus stored runnable PoC scripts executed in a sandbox as
  a proof engine. *Trade-off:* closest to the literal source; introduces arbitrary-code execution
  in a security tool, overlaps existing replay, and depends on the deferred sandbox/egress track.
  *Rejected for now:* risk and dependency outweigh the marginal trust gain over recorded replay.
- **C — Chaining-first minimal.** Only first-class chains + trust-gate unification now; defer export
  and benchmark. *Rejected:* leaves the benchmark (which measures every later change) unfixed and
  the trust story only half-surfaced.

**Decision: Approach A.**

---

## 5. Current-state audit (the key reframing)

The source plans assumed a blank slate. The audit found ARTEX already implements most of the
"finding trust" surface. Each line cites code.

### 5.1 Finding trust / verification — ~80% present
- **Three independent axes, deliberately separated:** triage `findings.status`
  (`pending|in_progress|confirmed|resolved|fixed|false_positive|ignored|duplicate|risk_accepted`,
  `db/findings.go:103-113`); report stage `findings.report_state`
  (`none|submitted|accepted|rejected|duplicate`, `db/findings.go:140-146`); and a machine-checked
  **verification axis** `verification_status`
  (`verified|unverified|blocked|not_assessed|false_positive`, `db/finding_verification.go:10-16`)
  with `poe_level` 0–4 (`db/schema.sql:1318-1327`).
- **The "S1 receipt" gate** (the only path to `verified`): `update_finding_report` →
  `assessFindingVerification` (`server/finding_verification.go:162-228`) requires ≥1 bound
  `proof`/`verification` traffic snapshot, declared `poe_level ≥ 3`, and every `evidence_quote`
  found verbatim (whitespace-normalized) in a bound response body/header.
- **`prove_goal`** has a *separate* gate (`agent/tools.go:1791-2014`, `VerifyFindingProofForNode`
  `db/finding_traffic.go:819-908`): ≥1 server-verified bound `traffic_ref` whose host matches the
  finding's asset, with evidence-version fencing.
- **The defect:** `report_finding` inserts the exploration node as `state='confirmed'`
  *unconditionally* (`db/finding_traffic.go:603`) and leaves `findings.status` at `pending`; and
  the `prove_goal` gate and the `verified` S1 gate are **parallel, neither consulting the other**.
  → *This is the unification target.*

### 5.2 Replay — present but gated off and narrow
- **Clean-room retest** (`server/clean_room.go`): model-driven, *blinded* to name/class/severity,
  re-sends the recorded exchange with a restricted toolset, judged on whether matching traffic was
  captured (+ marker execution for XSS).
- **Deterministic server replay** (`server/clean_room_replay.go`): no model; re-sends recorded
  baseline→proof→baseline requests and judges fresh responses against quotes; "can only confirm."
- **Gates/limits:** opt-in `ARTEX_CLEAN_ROOM_RETEST` (off by default), high/critical findings only,
  single-request HTTP classes only (race/timing/blind/stored/OOB excluded).

### 5.3 Retest — mature, single-finding
- `finding_retests` table + retester role (`agent/retester.go`): snapshots the finding, runs a
  targeted re-verification **plus a required negative control** (`ErrRetestNegativeControlRequired`,
  `db/finding_retests.go:34,243-245`). A `fixed` verdict auto-moves triage status; a retest verdict
  **never** moves `verification_status` ("a retest verdict alone is not S1 proof").
- `agent/poc_repair.go` is a *diagnostic* (why did the proof check fail), not a replay engine.

### 5.4 Vulnerability chaining — in-memory only (the real gap)
- Rich **perception** layer: `UnlockedChain` (`agent/chain_perceptor.go:102-119`) recomputed each
  planner round, surfaced transiently as `unlocked_chains`; a **capability ledger**
  (`agent/capability_chain.go`) storing held/required/closed capabilities as `fact` nodes with a
  shortest-path escalation model; `finding_chains.go` two-finding pair rules; an intent routing
  marker `steered_chains` (`db/intent_chains.go`).
- **Absent:** no `chain` node kind (kinds are `begin|goal|intent|fact|finding|hint|digest`,
  `db/constants.go:5-11`, CHECK at `db/schema.sql:186`), no chain table, no combined severity, no
  end-to-end chain PoC, no `report_chain` tool, no operator builder, no chain-level replay.

### 5.5 Remediation export — partial
- Report exports exist (`md-single|md-zip|csv|json`) via `GET /api/exploration/findings/export`
  (`server/server.go:3439`, `report/findings.go`), rendering impact/repro/traffic/`## Remediation`
  prose — but as a *human report*, not a prompt addressed to a coding agent.
- An **inbound MCP server** exists (`cmd/purplespider-mcp-server/main.go`, stdio JSON-RPC): tools
  `artex_list_findings`, `artex_get_task_report`, `artex_list_finding_retests`,
  `artex_start_finding_retest`, `artex_set_finding_status`, etc. **No** per-finding-detail or
  `get_remediation_prompt` tool; stdio-only (no HTTP transport).
- ARTEX is DAST → findings carry HTTP traffic refs, **no source `file:line`** (grey-box is Track 2).

### 5.6 Benchmark — proof-gated harnesses exist, incomplete
- `scripts/benchmark/run_bench.py` (Juice Shop / external DrostBench, independent pinned judge,
  falsification battery, proof-gated `detection_rate` with Wilson intervals, R2 traffic-ref
  verification) and `scripts/xbow_bench.py` (objective flag oracle). Deterministic **scorer/judge
  unit tests run in CI** (`.github/workflows/ci.yml:483-497`).
- **Gaps:** no bundled in-repo vulnerable-app suite (apps pulled externally); `docker-compose.bench.yml`
  references a **missing** `Dockerfile.bench` and `bench/` dir (one-command flow is broken); scored
  end-to-end runs are **not** in CI; proof-gated recall is reported as `detection_rate`, not a named
  **proven-recall** headline, and its gating is disableable (`--skip-traffic-verify`).

### 5.7 Cost — computed and enforced, not surfaced per task
- Full token metering (`db/llm_usage.go`), editable per-model price table
  (`llm_profiles.price_*_per_m`), per-call/per-task cost (`TaskLLMSpendWithCost`) **enforced in
  budgets** (`server/engine_budget.go`). **Gaps:** cost not surfaced per-task/per-run in API/UI
  (only a global per-profile dashboard), labeled **EUR** not `$`. *(Belongs to Track 2's surfacing
  work; noted here because it's adjacent and nearly free.)*

---

## 6. The umbrella: feature tracks (phased)

Each track lists the **feature** (product-name-free), its **current state** here, and a one-line
**build intent**. Only Track 1 is build-ready (section 7); Tracks 2–5 are roadmap and get their own
audit + design before building.

### Track 1 — Finding trust & evidence  *(BUILD FIRST; detailed in §7)*
| Feature | Current state | Build intent |
|---|---|---|
| Unified "proven" concept gating `confirmed`/`prove_goal` | Partial/fragmented (§5.1) | Unify the parallel gates into one auditable concept |
| Replay as a standard validation step | Present, opt-in/narrow (§5.2) | Promote to configurable-default; widen classes incrementally |
| First-class vulnerability chains | In-memory only (§5.4) | New stored chain entity + `report_chain` tool + operator builder + chain replay |
| Remediation hand-off | Partial (§5.5) | Ready-to-paste remediation prompt + `get_remediation_prompt` MCP tool |
| Proven-recall benchmark in CI | Partial/broken (§5.6) | Bundle a small app suite, fix compose, name proven-recall, scored nightly job |

### Track 2 — Grey-box & coverage
| Feature | Current state | Build intent |
|---|---|---|
| Read-only source ingestion + route/endpoint extraction, correlated to live findings | Absent (DAST only) | New `codescan/` read tools feeding exploration nodes (new `code_fact` kind); read-never-execute, `-I` interpreters, honor ignore files |
| Per-role test users → authorization-matrix testing (replay each endpoint across roles/unauth, diff) | Partial (creds discovered, no structured input) | Task input for `{role, headers, creds}` + a deterministic `authz_probe` tool + an `authz-matrix` skill |
| Route-centric attack-surface graph + "never probed" highlighting | Partial (asset-coverage graph exists) | Route/flow overlay on the existing coverage graph |
| Per-task / per-run **$** cost surfaced | Computed, not surfaced (§5.7) | Add cost to task/run API + UI; currency label configurable |

### Track 3 — Safe autonomy & governance
| Feature | Current state | Build intent |
|---|---|---|
| Unified **scope authority**: written authorization, environment class (staging/controlled/isolated vs production), permitted technique classes, deny-list, time windows, autonomy ceiling | Partial (scope/guard/intercept exist; no authority object) | A scope-authority layer over `company_scope`/`task_scope`/`guard`; authorize-at-create/claim/act |
| Autonomy levels incl. a **gated full-auto** (exploitation without per-action approval) — staging/isolated only, signed authorization + explicit grant, production always refused; halt/budget/audit unwaivable | Absent (approvals are per-action) | Ceiling + grant model; full-auto behind a hard release gate (legal/insurance) and off by default |
| Hardened per-run sandbox + egress allowlist for tool exec and replay | Partial (`sandbox/` pkg, egress governor exist) | Finish per-task container isolation; fail-closed, opt-in |
| Approval surfacing / audit roll-up | Present (`intercept` history) | Extend audit detail for new act types |

### Track 4 — Exposure management (EASM)
| Feature | Current state | Build intent |
|---|---|---|
| Passive unknown-asset discovery (certificate transparency, passive DNS, ASN/RDAP reverse, seed pivoting) producing **candidates**, never auto-scanned | Absent (ARTEX scans declared scope) | New passive-discovery stage → candidate state requiring human ownership approval before any packet |
| Subdomain + app/API-surface inventory on owned targets | Partial (DNS enum exists) | Bounded, flagged engine stages; no new egress/exploit path |
| Cloud external-exposure discovery | Absent | Passive attribution + external-observability check on owned cloud footprint |
| Change-detection + new-exposure alert stream | Absent | Diff vs prior state; one alert per real new critical exposure |
| EASM effectiveness metrics | Absent | Discovery rate, unknown/known ratio, MTTR-to-validate, coverage |
| Adaptive discovery/triage agent | Absent | Bounded agent that *plans/proposes*; autonomy none for packet-sending/scope-changing acts |

### Track 5 — GRC / security-practice (largest departure; clean-room concepts only)
| Feature | Current state | Build intent |
|---|---|---|
| Framework library (requirement trees, versioned, OSCAL import, BYOL) | Absent | Native GRC data model; no third-party GRC code/content |
| Assessments & campaigns (result vs workflow status kept separate, author≠reviewer, lock at sign-off) | Absent | Assessment engine |
| Reference/applied controls + mappings (OLIR relations, weakest-hop coverage) | Absent | Control model |
| Evidence store with revisions/hashes/approval/expiry | Partial (finding evidence store exists; not GRC-grade) | Generalize to an audit-grade evidence dataset |
| **Continuous control monitoring**: controls proven by live telemetry; "unknown" never a pass | Absent | Control-test engine over data ARTEX already collects |
| Policies, risk register (likelihood×impact, inherent/current/residual), acceptances/exceptions (independent approver) | Absent | Risk model |
| Audits (read-only auditor role, sign-off), third-party risk, maturity, regulatory-reporting clocks | Absent | Governance surfaces |
| One risk model & prioritization (CVSS+KEV+EPSS+SSVC tree+validated-exploitability+control state; raise freely, lower only on evidence; factor breakdown) | Partial (`cvss/`, enrich exist) | Unified scorer |
| Analytics/reporting views (command centre, heatmaps, exploitation paths, SLA burn-down, board/auditor pack) | Partial (`report/` exists) | View layer |
| AI-suggestion layer (every model call governed/redacted; AI suggests, a person decides; no AI verdict approves) | Partial (provider pool, policy exist) | Governed copilot pattern |

---

## 7. Track 1 — build lanes (build-ready)

Five lanes, each a reviewable PR (or short series). Ordered so each lands on a settled base.
Every lane: build + `go test -p 1` (+ DB suites on a throwaway Postgres) + `go vet` + `gofmt` +
web `test:*`/CI step where UI changes, and a docs note. No trust boundary weakened.

### Lane 1A — Unify the "proven" trust gate  *(do first)*
**Problem:** `report_finding` marks nodes `confirmed` unconditionally (`db/finding_traffic.go:603`);
`prove_goal` and the `verified` S1 state are parallel gates that don't consult each other (§5.1).
**Decision (revised after reading the flow — supersedes the earlier D1):** ARTEX already has *two*
evidence-based proof concepts, both correct: (i) the **`prove_goal` gate** = ≥1 bound server-verified
traffic snapshot whose host matches the finding's asset (`VerifyFindingProofForNode`); (ii) the
stricter editorial **`verification_status = verified`** (S1: POE≥3 + verbatim quotes). A finding may
legitimately close a goal while `unverified` (quotes omitted, which the reporter guidance explicitly
permits). Therefore Lane 1A **keeps `prove_goal`'s gate as-is** (no "require verified" tightening,
which would break autonomy) and instead **unifies + surfaces**. The finding **node** state machine
(`confirmed`/`dismissed`) is **not** touched (invasive; it is lifecycle, not a trust claim).
**Build:**
- A single server-side **proof-status** derived from existing data, with no schema churn:
  `proven` = `VerifyFindingProofForNode(...).Proven`; `verified` = `verification_status == verified`.
  Expose it (additive) on the finding read models — the `list_findings` agent tool and the HTTP
  finding list/detail — so the planner and operators see proof at a glance.
- **Surface honestly** in the UI findings table/detail: a trust badge that distinguishes
  *Proven* (receipts), *Verified* (S1), and *Unverified* — so a `confirmed`/`confirmed`-node finding
  is never shown as trustworthy without receipts (this is the overclaim fix).
- **`confirmed` disposition reflects proof:** when `set_finding_status` sets `confirmed` on a finding
  that is neither proven nor verified, it is recorded/surfaced as a confirmed-but-unverified operator
  decision (the operator action is the recorded override); no silent "trusted confirmed."
- **`prove_goal` small consistency add only:** additionally refuse a finding whose
  `verification_status ∈ {false_positive, blocked}` (negative signals), on top of today's triage
  refusal. No other tightening.
**Where:** `agent/tools.go` (`listFindings`, `proveGoal`), `server/finding_verification.go` /
finding read handlers, `db/finding_verification.go`, `db/findings.go`; `web/src/.../findings` table
+ detail badge. Reuse `VerifyFindingProofForNode`; no migration expected.
**Tests:** proof-status is `proven` iff bound matching proof traffic exists, else not; a `verified`
finding reports verified; `prove_goal` refuses a `false_positive`/`blocked` verification finding;
`prove_goal` still accepts a proven-but-`unverified` finding (no autonomy regression); the badge
renders the three states.
**Acceptance:** no finding is surfaced as trustworthy ("confirmed") without receipts; autonomous
goal-closing for proven-but-unverified findings is unchanged.

### Lane 1B — Promote clean-room replay toward a standard step
**Build:** make clean-room/deterministic replay (`server/clean_room.go`, `clean_room_replay.go`)
configurable rather than a single off-by-default env flag: a setting with values
`off | high_critical | all` (**default `off`** — preserving today's shipped behavior; the gain is
fleet-wide configurability without an env var, not a silent default change — *builder-check call,
see Appendix B*), still fail-closed, still bounded to the classes it supports; record pass/fail as
today. Note a model-driven retest is minutes long and spends tokens, so flipping the default on is
an operator decision, not ours to make for them. Widen supported classes only where deterministic
(leave race/blind/stored/OOB explicitly out, documented). Feed a successful replay into the Lane 1A
proven predicate.
**Where:** `server/clean_room*.go`, settings (`db` settings table + System→Settings UI), docs.
**Tests:** setting matrix; replay still refuses unsupported classes; a confirmed replay promotes to
proven; off preserves current behavior.
**Acceptance:** replay can be turned on fleet-wide without an env var; proven findings can cite a
replay receipt.

### Lane 1C — First-class vulnerability chains  *(the greenfield piece)*
**Build on** the existing perceptor + capability ledger + per-finding retest (§5.4), do **not**
replace them.
- New stored entity: add `chain` to node kinds (`db/constants.go` + idempotent CHECK update in a
  new `db/migrations/*.sql`, with per-kind state values), **or** a dedicated `finding_chains` table
  (decide per Q3; node-kind reuse keeps the two-graph model uniform). A chain stores: ordered member
  finding refs, a combined severity/impact (derived, overridable), and a single end-to-end PoC =
  the ordered recorded exchanges of its members.
- New agent tool `report_chain` (members + combined impact) alongside `report_finding`.
- Operator builder: API + UI to assemble/edit a chain from existing findings.
- Chain "proven" semantics (*builder-check call, see Appendix B*): a chain is **proven when every
  member finding is independently proven (Lane 1A) AND the ordered member sequence is attested** (by
  the reporting agent or the operator) — **not** by a verbatim end-to-end re-send. The deterministic
  replay engine (`server/clean_room_replay.go`) rejects multi-step/stateful/once-only classes by
  design and re-sends recorded bytes verbatim, so it cannot reproduce a chain where step N+1 needs a
  token harvested live from step N. True model-driven end-to-end chain reproduction is a documented
  **future enhancement**, not Lane 1C. Lane 1B is still reused to (re)prove the individual members.
**Where:** `db/` (migration + store), `agent/toolcatalog.go`/`tools.go`, `server/` (chain
routes), `web/` (builder + graph overlay), reuse `agent/chain_perceptor.go` outputs as *suggested*
chains.
**Tests:** a chain persists with ordered members + combined severity; `report_chain` round-trips;
operator builder CRUD; a chain is proven only when all members are proven and ordering is attested;
an unproven member blocks chain-proven; deleting a member updates the chain and its proven state.
**Acceptance:** a multi-step exploit is stored, visible, and shown as proven only when every member
is independently proven and the sequence is attested.

### Lane 1D — Remediation hand-off
**Build:**
- A per-finding **remediation-prompt** export: a new `format=agent-prompt` (or a dedicated
  endpoint) that packages impact + reproduction + request/response + remediation prose into one
  ready-to-paste prompt addressed to a coding agent. Reuse `report/findings.go` material.
- An MCP tool `artex_get_remediation_prompt` (and a per-finding detail tool) on the existing inbound
  MCP server (`cmd/purplespider-mcp-server/main.go`). HTTP transport is optional (Q4) — default keep stdio.
- No source location (ARTEX is DAST); the prompt says so and points at the HTTP evidence.
**Where:** `server/server.go` (export handler), `report/findings.go`, `cmd/purplespider-mcp-server/main.go`.
**Tests:** prompt contains impact/repro/traffic/remediation; MCP tool returns it for a finding id;
JSON export still strips head snapshots as today.
**Acceptance:** one action turns a finding into a fix request a coding agent can act on.

### Lane 1E — Proven-recall benchmark in CI
**Build:**
- Bundle a **small, pinned, in-repo** intentionally-vulnerable app (or a pinned digest + a tiny
  purpose-built app) so the suite runs without external fetch; keep Juice Shop/DrostBench/XBOW as
  optional external corpora.
- **Ground-truth provability constraint (*builder-check call, see Appendix B*):** the bundled app's
  ground-truth vulns must each be **provable through the proof-gated headline path** — i.e.
  single-request, deterministic, bound-traffic+verbatim-quote-verifiable classes. Blind/stored/
  race/chained vulns are excellent engine targets but are *not* valid headline ground truth (the
  proof gate can't count them, so recall would read ~0 or flap). Whoever authors the ground truth
  designs the app so every headline GT entry is provable; richer classes go in an optional,
  non-gating corpus.
- Fix the one-command flow: add the missing `Dockerfile.bench` + `bench/` or repoint
  `docker-compose.bench.yml` at a real target (decide per Q5).
- Surface a single named **proven-recall** headline (proof-gated `detection_rate`), with the
  proof/traffic gating **not disableable** in the headline path.
- Add a **scheduled/on-demand scored** job (D2) that holds its own provider creds + token budget,
  runs the harness end-to-end against the bundled app, and publishes the proven-recall number as
  **informational** — it does **not** gate `main`. PR CI keeps only the existing deterministic
  scorer/judge unit tests.
**Where:** `scripts/benchmark/`, `scripts/xbow_bench.py`, `docker-compose.bench.yml`,
`.github/workflows/` (new nightly job), `docs/XBOW_BENCHMARK.md`.
**Tests:** scorer tests still pass; headline path refuses to count unproven findings; nightly job
runs offline against the bundled app.
**Acceptance:** `main` publishes a reproducible proven-recall number; a regression in finding
quality moves it.

---

## 8. Sequencing

**Within Track 1:** 1A (trust unification) → 1B (replay promotion, feeds 1A's predicate) → 1E
(benchmark, so later changes are measured) → 1C (chains) → 1D (remediation export). 1D and 1E are
independent of 1C and can parallelize.

**Across tracks:** Track 1 → checkpoint → Track 2 (grey-box/coverage, incl. $ cost surfacing) →
Track 3 (governance/sandbox; prerequisite for any executable-PoC reconsideration) → Track 4 (EASM)
→ Track 5 (GRC). Tracks 4 and 5 are large enough to be their own programmes and are re-brainstormed
before starting.

## 9. Risks

- **R1 Trust regression.** Changing the `confirmed`/`prove_goal` gates could break existing flows or
  over-restrict. *Mitigation:* a recorded human-override path; extensive gate tests; evidence-version
  fencing preserved; ship behind tests that encode the current passing scenarios.
- **R2 Chain entity scope creep.** *Mitigation:* reuse perceptor/capability/retest; store only
  members + derived severity + ordered-exchange PoC; no new reasoning engine.
- **R3 Benchmark honesty.** *Mitigation:* proof-gating non-disableable in the headline; publish
  method + per-app results; independent judge kept.
- **R4 Executable-PoC pressure.** The source text wants runnable PoCs; declared a non-goal.
  *Mitigation:* documented decision; revisit only after Track 3's hardened sandbox.
- **R5 Repo contribution limits.** Strict, line-by-line security review. *Mitigation:* each lane a
  small PR; migrations fix-forward; follow `CLAUDE.md` exactly.

## 10. What's left to the builder

- Exact field-level reconciliation of the two trust gates (Lane 1A) once Q1/Q2 are answered.
- Chain storage choice (node-kind vs table) once Q3 is answered.
- MCP transport (Q4) and benchmark-fixture choice (Q5).
- Per-lane test lists above are the floor, not the ceiling; follow TDD.
- Tracks 2–5 each need their own current-state audit and build-ready spec before implementation.

---

## Appendix A — Owner decisions

### A.1 Settled (builder-level calls; change if you disagree)
- **Trust-axis naming:** surface as `unverified | verified | proven`.
- **Chain storage (Lane 1C):** a new `chain` **node kind** (keeps the two-graph model uniform),
  with a `proven_at`/members payload; not a separate table.
- **MCP transport (Lane 1D):** keep **stdio** only; no HTTP transport in Track 1.
- **Benchmark fixture (Lane 1E):** a **tiny purpose-built** in-repo vulnerable app for the CI
  headline; external corpora (Juice Shop/DrostBench/XBOW) stay optional.
- **Replay default (Lane 1B):** default **`off`** (no silent behavior change); configurable.
- **Chain-proven semantics (Lane 1C):** all-members-proven + ordering-attested; no verbatim
  end-to-end re-send (engine rejects multi-step by design).
- **Benchmark ground truth (Lane 1E):** headline GT entries must be proof-gate-provable.

### A.2 Owner decisions (DECIDED 2026-12-28)
- **D1 (Lane 1A) — `prove_goal` gate: DECIDED → keep the existing evidence gate; unify + surface
  (revised after reading the flow).** The first D1 answer ("require verified + recorded override")
  was revisited once it was clear ARTEX's `prove_goal` gate is *already* evidence-based (bound
  server-verified traffic matching the asset host) and distinct from the stricter `verified`
  editorial state, and that findings legitimately close goals while `unverified`. Requiring
  `verified` would refuse that legitimate class and force a human override, breaking autonomy.
  Final decision: **keep `prove_goal`'s gate unchanged**, surface a derived proof-status everywhere
  so nothing reads as trustworthy without receipts, make the `confirmed` disposition reflect proof,
  and add only a small refusal for `verification_status ∈ {false_positive, blocked}`. See Lane 1A.
- **D2 (Lane 1E) — scored benchmark: DECIDED → manual/scheduled, not a PR gate.**
  PR CI keeps only the existing deterministic scorer/judge unit tests (no provider creds, no
  budget, no nondeterminism in the PR gate). The scored end-to-end proven-recall run is **on-demand
  or a scheduled job that holds its own creds/budget** and publishes the number as informational,
  never blocking `main`. Lane 1E builds the runner + the bundled app + the named proven-recall
  headline, and wires the scheduled/manual job — not a required CI check.

## Appendix B — Builder-check log (2026-12-28)

A fresh builder reviewed this doc against the cited code and confirmed the current-state audit
(§5) is accurate. Five load-bearing items were raised; resolutions:
- **Trust-gate recompute vs stored column + prove_goal strictness** → surfaced as owner decision D1
  (A.2); implementation uses one shared server-side "proven" predicate both paths call.
- **Chain "proven" is contradicted by the verbatim replay engine** → resolved in Lane 1C (all
  members proven + ordering attested; model-driven end-to-end deferred).
- **Scored nightly needs an LLM provider/budget/nondeterminism in CI** → surfaced as owner
  decision D2 (A.2).
- **Bundled-app ground truth must be proof-gate-provable** → added as a Lane 1E constraint.
- **Replay default would silently flip off→on** → Lane 1B default set to `off`.
