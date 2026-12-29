# db/llm_context.go

- LLMContext · struct · L12-L32 — LLMContext
- TotalMeasuredBytes · method · L36-L39 — func (c LLMContext) TotalMeasuredBytes() int64
- LLMContextSectionShares · struct · L46-L54 — LLMContextSectionShares
- ComputeLLMContextShares · function · L61-L100 — func ComputeLLMContextShares(rows []LLMContext) LLMContextSectionShares
- LLMContextGroupStat · struct · L103-L120 — LLMContextGroupStat
- LLMContextTaskStat · struct · L123-L132 — LLMContextTaskStat
- LLMContextSummary · struct · L135-L138 — LLMContextSummary
- LLMContextQuery · struct · L141-L145 — LLMContextQuery
- InsertLLMContext · method · L149-L177 — func (d *DB) InsertLLMContext(c *LLMContext) error
- LLMContextSummary · method · L202-L317 — func (d *DB) LLMContextSummary(q LLMContextQuery) (*LLMContextSummary, error)
