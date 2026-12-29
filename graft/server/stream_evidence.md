# server/stream_evidence.go

- parseStreamHeader · function · L17-L41 — func parseStreamHeader(line []byte) (int, bool)
- streamMessages · function · L46-L73 — func streamMessages(snap db.TrafficEvidenceSnapshot, body []byte) []string
- parseBudgetReader · struct · L87-L92 — parseBudgetReader
- Read · method · L94-L114 — func (r *parseBudgetReader) Read(p []byte) (int, error)
- looksLikeJSONObjectStart · function · L119-L131 — func looksLikeJSONObjectStart(s string, start int) bool
- findBalancedBraceSpan · function · L137-L170 — func findBalancedBraceSpan(s string, start int) (end int, closed bool)
- cutBeaconBudgeted · function · L174-L209 — func cutBeaconBudgeted(s string, failedBudget *int) (hit bool, exhausted bool)
- stripRejectedEmbeddedJSON · function · L219-L362 — func stripRejectedEmbeddedJSON(snap db.TrafficEvidenceSnapshot, message string) (chunks []string, rejected bool, note string, outputs []string)
- streamClaim · function · L367-L448 — func streamClaim(snap db.TrafficEvidenceSnapshot, messages []string) boundClaim
