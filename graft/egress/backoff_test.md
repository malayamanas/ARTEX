# egress/backoff_test.go

- backoffClock · struct · L12-L12 — backoffClock
- add · method · L14-L14 — func (c *backoffClock) add(d time.Duration)
- newTestBackoff · function · L16-L26 — func newTestBackoff(t *testing.T) (*Backoff, *backoffClock)
- turn · method · L30-L39 — func (c *backoffClock) turn(t *testing.T, b *Backoff, key string) time.Duration
- wantLevel · function · L41-L50 — func wantLevel(t *testing.T, b *Backoff, key string, want int)
- retry · function · L52-L52 — func retry(v string) http.Header
- TestBackoffHoldsOnlyTheLimitedHost · function · L54-L72 — func TestBackoffHoldsOnlyTheLimitedHost(t *testing.T)
- TestBackoffLevels · function · L74-L125 — func TestBackoffLevels(t *testing.T)
- TestBackoffRetryAfter · function · L127-L155 — func TestBackoffRetryAfter(t *testing.T)
- TestBackoffWaitIsBounded · function · L159-L173 — func TestBackoffWaitIsBounded(t *testing.T)
- TestBackoffWait · function · L175-L196 — func TestBackoffWait(t *testing.T)
- TestBackoffOff · function · L198-L211 — func TestBackoffOff(t *testing.T)
- TestRateLimited · function · L213-L237 — func TestRateLimited(t *testing.T)
- TestRetryAfterIsNotBounded · function · L239-L262 — func TestRetryAfterIsNotBounded(t *testing.T)
