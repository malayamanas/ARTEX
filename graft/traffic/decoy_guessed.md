# traffic/decoy_guessed.go

- decoyBaseline · struct · L31-L36 — decoyBaseline
- decoyHeaders · struct · L44-L47 — decoyHeaders
- newDecoyHeaders · function · L49-L58 — func newDecoyHeaders(h http.Header) decoyHeaders
- has · method · L60-L63 — func (d decoyHeaders) has(name string) bool
- newDecoyBaseline · function · L65-L91 — func newDecoyBaseline(headers []decoyHeaders) decoyBaseline
- missing · method · L94-L105 — func (b decoyBaseline) missing(hdr decoyHeaders) []string
- upstreamSignature · function · L109-L117 — func upstreamSignature(hdr decoyHeaders) string
- hasOwnIdentity · function · L121-L128 — func hasOwnIdentity(hdr decoyHeaders) bool
- confirmedRoutes · function · L132-L149 — func confirmedRoutes(records []decoyRow) map[string]bool
- blockLikeStatus · function · L153-L156 — func blockLikeStatus(status int) bool
- guessedDecoys · function · L162-L229 — func guessedDecoys(records []decoyRow) (map[string][]string, int)
- guessedDecoySignals · function · L233-L279 — func guessedDecoySignals(records []decoyRow, decoys map[string][]string, baseline int, quar map[string]string, hostDisplay string) []PassiveSignal
