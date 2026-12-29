# server/llmretry.go

- retryPolicy · method · L21-L26 — func (s *Server) retryPolicy() db.LLMRetryPolicy
- resolveRetry · function · L31-L42 — func resolveRetry(o db.RetryOverride, pol db.LLMRetryPolicy) agent.RetryConfig
- applyProfileRetry · method · L45-L50 — func (s *Server) applyProfileRetry(cfg *agent.Config, p *db.LLMProfile)
- applyRetryPolicy · method · L58-L63 — func (s *Server) applyRetryPolicy()
- modelErrorRetryPolicy · method · L67-L80 — func (e *Engine) modelErrorRetryPolicy() (retries int, backoff time.Duration)
- emptyTurnNudgeLimit · method · L94-L106 — func (e *Engine) emptyTurnNudgeLimit() int
