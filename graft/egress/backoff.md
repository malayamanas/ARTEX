# egress/backoff.go

- Backoff · struct · L33-L37 — Backoff
- backoffHost · struct · L39-L45 — backoffHost
- NewBackoff · function · L49-L55 — func NewBackoff() *Backoff
- host · method · L59-L78 — func (b *Backoff) host(key string, now time.Time) *backoffHost
- Limited · method · L82-L107 — func (b *Backoff) Limited(key string, header http.Header)
- Answered · method · L110-L129 — func (b *Backoff) Answered(key string)
- Wait · method · L134-L168 — func (b *Backoff) Wait(ctx context.Context, key string) error
- RetryAfter · function · L172-L188 — func RetryAfter(h http.Header, now time.Time) (time.Duration, bool)
- RateLimited · function · L196-L213 — func RateLimited(status int, header http.Header, body []byte) bool
