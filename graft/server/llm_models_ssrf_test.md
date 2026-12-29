# server/llm_models_ssrf_test.go

- dialTestServerForHosts · function · L24-L37 — func dialTestServerForHosts(routes map[string]string, fallback func(ctx context.Context, network, addr string) (net.Conn, error)) func(ctx context.Context, network, addr string) (net.Conn, error)
- newTestTLSServer · function · L41-L78 — func newTestTLSServer(t *testing.T, dnsNames []string, h http.Handler) (*httptest.Server, *x509.CertPool)
- TestLLMModelsRefusesLoopbackBeforeRequest · function · L80-L122 — func TestLLMModelsRefusesLoopbackBeforeRequest(t *testing.T)
- TestLLMModelsDefaultOllamaAllowedWithoutSeam · function · L124-L191 — func TestLLMModelsDefaultOllamaAllowedWithoutSeam(t *testing.T)
- TestLLMModelsPrivateEndpointsAllowList · function · L193-L322 — func TestLLMModelsPrivateEndpointsAllowList(t *testing.T)
- TestLLMModelsRefusesMetadataAndRestrictedAddresses · function · L324-L400 — func TestLLMModelsRefusesMetadataAndRestrictedAddresses(t *testing.T)
- TestLLMModelsRefusesDisallowedSchemes · function · L402-L423 — func TestLLMModelsRefusesDisallowedSchemes(t *testing.T)
- TestLLMModelsRefusesRestrictedProxyAndTargetThroughProxy · function · L425-L546 — func TestLLMModelsRefusesRestrictedProxyAndTargetThroughProxy(t *testing.T)
- TestLLMModelsRefusesRedirectToLoopbackAndRestrictedHost · function · L548-L616 — func TestLLMModelsRefusesRedirectToLoopbackAndRestrictedHost(t *testing.T)
- TestLLMModelsRedirectSchemePolicyAndCap · function · L618-L819 — func TestLLMModelsRedirectSchemePolicyAndCap(t *testing.T)
- TestLLMModelsChecksEveryCandidateURL · function · L821-L868 — func TestLLMModelsChecksEveryCandidateURL(t *testing.T)
- TestLLMModelsPublicEndpointWorks · function · L870-L916 — func TestLLMModelsPublicEndpointWorks(t *testing.T)
