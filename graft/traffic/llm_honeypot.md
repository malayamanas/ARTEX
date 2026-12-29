# traffic/llm_honeypot.go

- hasHoneypotBoilerplate · function · L52-L55 — func hasHoneypotBoilerplate(text string) bool
- honeypotFacts · struct · L58-L64 — honeypotFacts
- honeypotFactsOf · function · L66-L72 — func honeypotFactsOf(durationMS int64, reqHead, rawURL string, reqBody []byte) honeypotFacts
- llmHoneypotFamilies · function · L76-L88 — func llmHoneypotFamilies(records []decoyRow) []string
- plainPage · method · L90-L93 — func (r decoyRow) plainPage() bool
- latencyTracksSize · function · L95-L129 — func latencyTracksSize(records []decoyRow) bool
- agentBoilerplate · function · L131-L142 — func agentBoilerplate(records []decoyRow) bool
- stateFacts · struct · L146-L153 — stateFacts
- newStateFacts · function · L155-L177 — func newStateFacts(rec deceptionRecord) stateFacts
- inconsistentState · function · L179-L241 — func inconsistentState(records []decoyRow) bool
- seen · struct · L180-L183 — seen
- honeypotCredentials · function · L243-L254 — func honeypotCredentials(reqHead string) string
- jsonObjectID · function · L256-L272 — func jsonObjectID(body []byte) string
- jsonTopKeys · function · L276-L290 — func jsonTopKeys(body []byte) map[string]bool
- similarKeys · function · L294-L302 — func similarKeys(a, b []uint64) bool
- llmHoneypotSignal · function · L305-L315 — func llmHoneypotSignal(records []decoyRow, hostDisplay string) (PassiveSignal, bool)
