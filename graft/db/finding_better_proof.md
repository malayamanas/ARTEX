# db/finding_better_proof.go

- ImproveFindingProofTx · function · L38-L67 — func ImproveFindingProofTx(ctx context.Context, tx *sql.Tx, findingID int64, before, after *FindingTraffic, evidence string) ([]string, error)
- betterProof · function · L71-L105 — func betterProof(before, after *FindingTraffic, cors bool, hosts map[string]bool) ([]string, []FindingTrafficBinding)
- qualifyingProof · function · L107-L112 — func qualifyingProof(b FindingTrafficBinding, cors bool, hosts map[string]bool) bool
- answeredByHost · function · L116-L131 — func answeredByHost(s TrafficEvidenceSnapshot, hosts map[string]bool) bool
- repeatsProof · function · L136-L152 — func repeatsProof(control FindingTrafficBinding, all []FindingTrafficBinding, cors bool, hosts map[string]bool) bool
- evidenceURLHost · function · L154-L160 — func evidenceURLHost(raw string) string
- cleanHostName · function · L162-L164 — func cleanHostName(host string) string
- findingHostsTx · function · L168-L211 — func findingHostsTx(ctx context.Context, tx *sql.Tx, findingID int64, before *FindingTraffic, text string) (map[string]bool, error)
- mergeBetterEvidence · function · L214-L229 — func mergeBetterEvidence(current, evidence string, added []FindingTrafficBinding, now time.Time) string
