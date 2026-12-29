# intercept/target_redirect_test.go

- hopServer · function · L23-L40 — func hopServer(t *testing.T, location string) (srv *httptest.Server, hits *atomic.Int64, key string)
- hop · function · L43-L55 — func hop(ctx context.Context, to string, from ...string) error
- gatedFetch · function · L57-L67 — func gatedFetch(ctx context.Context, rawURL string) (*http.Response, error)
- TestRedirectGateOffKeepsDefaultPolicy · function · L72-L121 — func TestRedirectGateOffKeepsDefaultPolicy(t *testing.T)
- TestRedirectToPinnedHostFollowed · function · L126-L151 — func TestRedirectToPinnedHostFollowed(t *testing.T)
- TestRedirectToPortZeroPinnedHostFollowed · function · L154-L161 — func TestRedirectToPortZeroPinnedHostFollowed(t *testing.T)
- TestRedirectToBlockedNameNotResolved · function · L166-L196 — func TestRedirectToBlockedNameNotResolved(t *testing.T)
- TestRedirectUnreadableHopBlocked · function · L200-L220 — func TestRedirectUnreadableHopBlocked(t *testing.T)
- atoiPort · function · L222-L229 — func atoiPort(t *testing.T, s string) int
