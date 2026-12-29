# Track 1 · Lane 1A — Unify & Surface Finding Proof Status — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Surface a single, honest proof-status on every finding (Proven / Verified / Unverified) so nothing reads as trustworthy without receipts, and keep `prove_goal`'s existing evidence gate while refusing only explicit negative verification states.

**Architecture:** Additive surfacing over existing machinery. ARTEX already has two evidence-based proof concepts — `VerifyFindingProofForNode` (bound server-verified traffic matching the finding's asset; the `prove_goal` gate) and `verification_status=verified` (the stricter S1 editorial state). Lane 1A derives one proof-status from these two existing signals and exposes it in the agent `list_findings` tool, the HTTP finding read models, and the web UI. It does **not** change the finding node state machine (`confirmed`/`dismissed`) and does **not** add a migration.

**Tech Stack:** Go 1.26 (`agent`, `server`, `db`), Next.js 16 / React 19 (`web/`), PostgreSQL.

**Spec:** `_dev/artex-umbrella-enhancement-plan.md` (Lane 1A in §7; decision D1 in Appendix A.2).

## Global Constraints

- Go tests run **`-p 1`** (shared Postgres); PG-dependent tests skip without `ARTEX_PG_DSN`. Keep them skippable.
- `gofmt -l .` clean; `go vet ./...` clean; `go build ./...` green; `go mod tidy -diff` shows no diff.
- Web: add a matching `test:*` script in `web/package.json` **and** a step in the `web` job of `.github/workflows/ci.yml` for any new web test (CONTRIBUTING.md).
- **No migration** and **no finding node-state change** in this lane (node `ck_node_state` stays `confirmed`/`dismissed`).
- Provider-generic; no new vendor-specific anything.
- **Do not weaken any trust boundary.** The proof-status is derived server-side from existing verified data; never trust a client-supplied proof flag.
- Small, focused commits — one per task.
- **Per-phase verification (user instruction):** at the end of the lane, build the Docker image **and** run the suite before claiming done (see Task 5). Per task, run that task's Go/web tests.

## Review Focus

- **A finding with a bound `baseline`-role snapshot but no `proof`/`verification` snapshot** must read as **not proven** (baseline alone never proves). → covered by Task 1 test.
- **A finding with proof traffic bound but whose asset host does not match the snapshot host** must read **not proven** (prevents any-traffic-proves-anything). → Task 1 test.
- **A proven-but-`unverified` finding** (traffic bound, quotes omitted) must still close a goal via `prove_goal` — no autonomy regression. → Task 2 test.
- **A `confirmed` finding that is neither proven nor verified** must be surfaced honestly (Confirmed · Unverified), never as a trusted/proven badge. → Task 3 (UI) test.
- **A finding whose `verification_status` is `false_positive` or `blocked`** must be refused by `prove_goal`. → Task 2 test.

---

### Task 1: Server-derived proof-status on finding read models

**Files:**
- Modify: `agent/tools.go` (`listFindings`, ~`:1347`) — add `proven` to each entry.
- Create: `server/finding_proof_status.go` — the shared annotator.
- Modify: `db/findings.go` (the finding→map serializer around `:345`, `add("verification_status", …)`) — only if the HTTP read model is built there; otherwise annotate in the HTTP handler. (Implementer: wire `proven` wherever `verification_status` is already emitted.)
- Test: `server/finding_proof_status_test.go`.

**Interfaces:**
- Consumes: `db.(*ExplorationStore).VerifyFindingProofForNode(ctx, nodeID, exchangeExists) (*db.FindingProofCheck, error)` (existing), `db.FindingProofCheck{Proven bool; Reason string}`, and the server's existing live-capture `exchangeExists` checker (the same one wired into `ToolSet.trafficProofChecker`).
- Produces: `func (s *Server) findingProven(ctx context.Context, nodeID int64) (proven bool, reason string)` — fail-closed: any error or unavailable checker → `(false, <reason>)`. A `proof_status` string derived as: `"proven"` when `findingProven` is true; else `"verified"` when `verification_status == "verified"`; else the raw `verification_status` (default `"unverified"`). Added to finding read JSON as `proven` (bool) and `proof_status` (string), beside the existing `verification_status`.

- [ ] **Step 1: Write the failing test** `TestFindingProven` in `server/finding_proof_status_test.go`:

```go
// table-driven, using a throwaway Postgres (skips without ARTEX_PG_DSN):
// a) finding with a proof-role snapshot whose host matches the asset  -> proven == true
// b) same finding but only a baseline-role snapshot                    -> proven == false
// c) proof snapshot bound but asset host mismatches snapshot host      -> proven == false
// d) no bound traffic                                                  -> proven == false
// and TestFindingProofStatusString: proven->"proven"; !proven+verified->"verified";
//    !proven+unverified->"unverified"; !proven+blocked->"blocked".
```

- [ ] **Step 2: Run it to verify it fails** — `go test -p 1 ./server -run TestFindingProof -v` → FAIL (undefined `findingProven`/helper).
- [ ] **Step 3: Implement** `findingProven` and the `proof_status` derivation in `server/finding_proof_status.go` using `VerifyFindingProofForNode` with the server's exchange-exists checker; fail closed. Wire `proven` + `proof_status` into the `list_findings` tool output and the HTTP finding list/detail response (reuse the per-finding node id already present). Batch the per-finding check in the list path.
- [ ] **Step 4: Run tests** — `go test -p 1 ./server ./agent -run 'Finding|ListFindings' -v` → PASS.
- [ ] **Step 5: Commit** — `feat(findings): derive and surface proof-status (proven/verified/unverified)`.

---

### Task 2: `prove_goal` refuses explicit negative verification states

**Files:**
- Modify: `agent/tools.go` — `validateGoalEvidenceNode` finding branch (`:1998-2020`).
- Test: `agent/tools_prove_goal_test.go` (or the existing prove_goal test file).

**Interfaces:**
- Consumes: the finding's `verification_status` (read via the exploration store / finding lookup already available to the ToolSet). Reuse `db.VerificationFalsePositive`, `db.VerificationBlocked`.
- Produces: no new exported symbol; an added refusal branch before the existing `VerifyFindingProofForNode` check.

- [ ] **Step 1: Write the failing test(s):**

```go
// TestProveGoalRefusesFalsePositiveVerification: a finding with
//   verification_status=false_positive (or blocked) is refused by prove_goal
//   even if it has bound matching proof traffic.
// TestProveGoalAcceptsProvenUnverified: a finding with bound matching proof
//   traffic and verification_status=unverified STILL proves the goal (no regression).
```

- [ ] **Step 2: Run to verify fail** — `go test -p 1 ./agent -run TestProveGoal -v` → FAIL.
- [ ] **Step 3: Implement** the refusal: in the finding branch, if the finding's `verification_status` is `false_positive` or `blocked`, return a refusal message (goal stays open) before the proof check. Leave the proven-but-`unverified` path untouched.
- [ ] **Step 4: Run** — `go test -p 1 ./agent -run TestProveGoal -v` → PASS.
- [ ] **Step 5: Commit** — `fix(prove_goal): refuse findings with negative verification state (false_positive/blocked)`.

---

### Task 3: UI trust badge — honest Proven / Verified / Unverified

**Files:**
- Modify: `web/src/app/(main)/function/findings/_components/findings-table.tsx` and the finding detail view (`web/src/app/(main)/function/tasks/detail/_tabs/findings-tab.tsx`).
- Modify: `web/src/lib/types.ts` — add `proven?: boolean; proof_status?: string;` to the `Finding` type (beside `verification_status`, `:582`).
- Create: `web/src/components/finding-proof-badge.tsx` (+ small pure helper for the label).
- Test: `web/scripts/finding-proof-badge.test.mjs` (pure label logic); register in `web/package.json` as `test:proof-badge` and add the CI step.

**Interfaces:**
- Consumes: `Finding.proven`, `Finding.proof_status`, `Finding.verification_status`, `Finding.status` from Task 1's JSON.
- Produces: `proofBadgeLabel(f): { label: "Proven" | "Verified" | "Unverified"; tone }` and, when `status === "confirmed"` but not proven and not verified, the detail view shows "Confirmed · Unverified" (confirmed is an operator disposition, not a proof claim).

- [ ] **Step 1: Write the failing test** `finding-proof-badge.test.mjs`:

```js
// proofBadgeLabel({proven:true}) -> "Proven"
// proofBadgeLabel({proven:false, verification_status:"verified"}) -> "Verified"
// proofBadgeLabel({proven:false, verification_status:"unverified"}) -> "Unverified"
// a confirmed+unverified+unproven finding -> detail label "Confirmed · Unverified"
```

- [ ] **Step 2: Run to verify fail** — `(cd web && node --test scripts/finding-proof-badge.test.mjs)` → FAIL.
- [ ] **Step 3: Implement** the pure helper + the badge component; render it in the findings table row and the detail header; add the type fields.
- [ ] **Step 4: Run** — `(cd web && npx tsc --noEmit)` and `(cd web && node --test scripts/finding-proof-badge.test.mjs)` → PASS. Add `"test:proof-badge"` to `web/package.json` and a matching step to the `web` CI job; run `bash scripts/test-verify.sh`.
- [ ] **Step 5: Commit** — `feat(web): finding proof badge (proven/verified/unverified)`.

---

### Task 4: Documentation

**Files:**
- Modify: `CLAUDE.md` or `docs/` finding-trust note — one short paragraph: the two proof concepts and the surfaced proof-status. (Folded here, not its own PR.)

- [ ] **Step 1:** Add a short "Finding proof-status" note (proven = receipts gate; verified = S1; surfaced in list/detail/UI; `prove_goal` unchanged except negative-state refusal).
- [ ] **Step 2: Commit** — `docs: finding proof-status`.

---

### Task 5: Lane verification gate (per the per-phase instruction)

- [ ] **Step 1: Format/vet/build** — `gofmt -l .` (empty), `go vet ./...`, `go build ./...`.
- [ ] **Step 2: Full Go suite** — `go test -p 1 ./...` (with `ARTEX_PG_DSN` set to a throwaway Postgres so DB tests run, per CLAUDE.md).
- [ ] **Step 3: Web checks** — `bash scripts/verify.sh --web-only --keep-going`.
- [ ] **Step 4: Build the Docker image** — `docker compose build artex` (and `artex-runner` if touched). Confirm it builds clean.
- [ ] **Step 5:** Report actual command output for Steps 1–4. Only mark Lane 1A complete when all pass. Then a whole-branch code review before merge (per `superpowers:requesting-code-review`).

---

## Self-review notes

- **Spec coverage:** Lane 1A spec bullets → Task 1 (derive + surface proof-status; `list_findings` + HTTP), Task 3 (honest UI badge incl. confirmed-but-unverified), Task 2 (prove_goal negative-state refusal). Node state machine untouched (spec decision). No migration (spec). ✔
- **No autonomy regression:** Task 2's `TestProveGoalAcceptsProvenUnverified` pins that proven-but-unverified still closes goals. ✔
- **Proportion:** plan carries signatures + test intents, not bodies. ✔
- **Open for implementer:** exact batching of the per-finding proof check in the list path; exact file where the HTTP finding read model is assembled (wire `proven` where `verification_status` is already emitted); badge styling to match the existing table.
