# agent/llm_timeout.go

- llmTimeoutError · struct · L40-L44 — llmTimeoutError
- Error · method · L46-L48 — func (e *llmTimeoutError) Error() string
- Unwrap · method · L50-L55 — func (e *llmTimeoutError) Unwrap() []error
- Timeout · method · L57-L57 — func (e *llmTimeoutError) Timeout() bool
- Temporary · method · L58-L58 — func (e *llmTimeoutError) Temporary() bool
- LLMResponseHeaderTimeout · function · L63-L65 — func LLMResponseHeaderTimeout() time.Duration
- LLMStreamIdleTimeout · function · L70-L72 — func LLMStreamIdleTimeout() time.Duration
- LLMRequestTimeout · function · L80-L86 — func LLMRequestTimeout() time.Duration
- parseLLMTimeoutEnv · function · L88-L101 — func parseLLMTimeoutEnv(key string, fallback time.Duration) time.Duration
- ApplyLLMTransportTimeouts · function · L106-L120 — func ApplyLLMTransportTimeouts(tr *http.Transport)
- llmTimeoutTransport · struct · L125-L129 — llmTimeoutTransport
- newLLMTimeoutTransport · function · L131-L143 — func newLLMTimeoutTransport(base http.RoundTripper, headerTimeout, streamIdleTimeout time.Duration) http.RoundTripper
- RoundTrip · method · L145-L215 — func (t *llmTimeoutTransport) RoundTrip(req *http.Request) (*http.Response, error)
- isResponseHeaderTimeoutErr · function · L217-L226 — func isResponseHeaderTimeoutErr(err error) bool
- idleTimeoutReadCloser · struct · L233-L240 — idleTimeoutReadCloser
- idleTimeoutErr · method · L242-L247 — func (r *idleTimeoutReadCloser) idleTimeoutErr() error
- Read · method · L249-L302 — func (r *idleTimeoutReadCloser) Read(p []byte) (int, error)
- Close · method · L304-L311 — func (r *idleTimeoutReadCloser) Close() error
