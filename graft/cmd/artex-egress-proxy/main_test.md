# cmd/artex-egress-proxy/main_test.go

- TestMain · function · L25-L31 — func TestMain(m *testing.M)
- proxyCommand · function · L34-L53 — func proxyCommand(t *testing.T, env ...string) (cmd *exec.Cmd, addr string)
- TestUnusableUpstreamProxyEndsTheProcess · function · L57-L72 — func TestUnusableUpstreamProxyEndsTheProcess(t *testing.T)
- TestMissingUpstreamProxyEndsTheProcess · function · L76-L82 — func TestMissingUpstreamProxyEndsTheProcess(t *testing.T)
- TestEgressProxyProcessUsesTheUpstreamProxy · function · L86-L188 — func TestEgressProxyProcessUsesTheUpstreamProxy(t *testing.T)
