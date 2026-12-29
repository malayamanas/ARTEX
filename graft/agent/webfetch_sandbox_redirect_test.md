# agent/webfetch_sandbox_redirect_test.go

- offlineResolver · function · L18-L25 — func offlineResolver(answers map[string]string) func(context.Context, string) ([]netip.Addr, error)
- redirectProxy · function · L30-L51 — func redirectProxy(t *testing.T, first, location string) (*httptest.Server, func() []string)
- sandboxRedirectCtx · function · L56-L67 — func sandboxRedirectCtx() context.Context
- TestSandboxWebFetchProxyRedirectChecksEgressPolicy · function · L73-L114 — func TestSandboxWebFetchProxyRedirectChecksEgressPolicy(t *testing.T)
- TestWebFetchProxyRedirectSandboxOffUnchanged · function · L118-L132 — func TestWebFetchProxyRedirectSandboxOffUnchanged(t *testing.T)
