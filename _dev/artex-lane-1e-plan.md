# Track 1 · Lane 1E — Proven-recall benchmark — Implementation Plan

**Goal:** Give the benchmark a single named **proven-recall** headline (proof+traffic
gated, non-disableable) and fix the broken one-command bench compose. Per decision
**D2** the scored end-to-end run stays **manual/scheduled, not a PR gate**, and it
needs an LLM provider, so it is not runnable in this sandbox; the deterministic
scorer logic is what PR CI covers and what this lane verifies.

**Spec:** `_dev/artex-umbrella-enhancement-plan.md` Lane 1E (§7; D2 in Appendix A.2).

## Scope (this lane)
- **Task 1 — scorer proven-recall (DONE):** `tally()` reports `proven_recall`, set
  only when the R2 capture-store traffic gate ran; `--skip-traffic-verify` yields
  `null`, so the headline cannot be inflated. Report headline line added. Python
  unit tests (`ProvenRecallTests`) + full `test_*.py` suite green — these run in CI.
- **Task 2 — fix `docker-compose.bench.yml`:** it builds a missing `Dockerfile.bench`
  and reads a missing `bench/` dir, so the documented one-command flow can't run.
  Repoint it at the real harness invocation / remove the dangling build, so the file
  is coherent. Verify: `docker compose -f docker-compose.bench.yml config` parses.
- **Task 3 — docs:** note proven-recall as the headline and that the scored run is
  manual/scheduled (D2).

## Environment-dependent remainder (ledgered follow-up, NOT this lane)
- A bundled tiny in-repo vulnerable app + ground-truth manifest whose entries are
  provable through the proof-gated headline path (single-request classes).
- A scheduled/manual scored CI job that holds provider creds + budget and publishes
  the proven-recall number (D2: informational, never a PR gate).
Both need an LLM provider + a running app and cannot be exercised in this sandbox;
they are documented for a provider-equipped environment.

## Gate
- `python3 -m unittest discover -s scripts/benchmark -p 'test_*.py'` green (CI parity).
- `docker compose -f docker-compose.bench.yml config` parses.
- gofmt/vet/build unaffected (no Go change); docker image unaffected (bench is separate).
- Fresh review; fast-forward + push main; delete branch (sole-dev policy).
