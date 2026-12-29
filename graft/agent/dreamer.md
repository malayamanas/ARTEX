# agent/dreamer.go

- Dreamer · struct · L20-L30 — Dreamer
- maxTokens · method · L39-L44 — func (d Dreamer) maxTokens() int
- DreamerSource · struct · L49-L56 — DreamerSource
- DreamerSnapshot · struct · L58-L64 — DreamerSnapshot
- DreamerCitation · struct · L66-L70 — DreamerCitation
- DreamerProposal · struct · L74-L81 — DreamerProposal
- DreamerReview · struct · L83-L89 — DreamerReview
- dreamerSourceKey · struct · L91-L94 — dreamerSourceKey
- DreamerCompletionError · struct · L130-L133 — DreamerCompletionError
- Error · method · L135-L135 — func (e *DreamerCompletionError) Error() string
- Unwrap · method · L136-L136 — func (e *DreamerCompletionError) Unwrap() error
- Reflect · method · L150-L201 — func (d Dreamer) Reflect(ctx context.Context, snapshot DreamerSnapshot) (*DreamerReview, llm.Usage, error)
- complete · method · L204-L226 — func (d Dreamer) complete(ctx context.Context, messages []llm.Message) (string, llm.Usage, error)
- dreamerRepair · function · L231-L241 — func dreamerRepair(answer string, reason error) []llm.Message
- dreamerSources · function · L243-L276 — func dreamerSources(snapshot DreamerSnapshot) ([]DreamerSource, map[dreamerSourceKey]string, error)
- dreamerText · function · L278-L280 — func dreamerText(s string, limit int) bool
- parseDreamerReview · function · L282-L351 — func parseDreamerReview(text string, sources map[dreamerSourceKey]string) ([]DreamerProposal, error)
