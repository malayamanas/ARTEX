# server/llm_test_ssrf_test.go

- failDials · function · L22-L27 — func failDials(t *testing.T, what string) func(ctx context.Context, network, addr string) (net.Conn, error)
- failDefaultTransportDials · function · L32-L39 — func failDefaultTransportDials(t *testing.T)
- llmTestResolver · function · L41-L51 — func llmTestResolver(_ context.Context, host string) ([]netip.Addr, error)
- TestLLMTestRefusesNonPublicTargetsBeforeDial · function · L55-L89 — func TestLLMTestRefusesNonPublicTargetsBeforeDial(t *testing.T)
- TestLLMTestPublicEndpointUsesGuardedTransport · function · L96-L124 — func TestLLMTestPublicEndpointUsesGuardedTransport(t *testing.T)
- TestLLMTestRefusesRedirectToMetadata · function · L128-L153 — func TestLLMTestRefusesRedirectToMetadata(t *testing.T)
- TestLLMTestDefaultOllamaAllowed · function · L157-L178 — func TestLLMTestDefaultOllamaAllowed(t *testing.T)
