# db/llmretry.go

- RetryRule · struct · L22-L25 — RetryRule
- Interval · method · L29-L34 — func (r RetryRule) Interval() time.Duration
- Or · method · L39-L47 — func (r RetryRule) Or(fallback RetryRule) RetryRule
- Clamped · method · L58-L72 — func (r RetryRule) Clamped() RetryRule
- Clamped · method · L76-L79 — func (o RetryOverride) Clamped() RetryOverride
- LLMRetryPolicy · struct · L84-L96 — LLMRetryPolicy
- Clamped · method · L99-L103 — func (p LLMRetryPolicy) Clamped() LLMRetryPolicy
- LLMRetryPolicy · method · L107-L120 — func (d *DB) LLMRetryPolicy() LLMRetryPolicy
- SetLLMRetryPolicy · method · L123-L129 — func (d *DB) SetLLMRetryPolicy(p LLMRetryPolicy) error
