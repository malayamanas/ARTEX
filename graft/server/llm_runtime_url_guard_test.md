# server/llm_runtime_url_guard_test.go

- fakeModelServer · function · L24-L34 — func fakeModelServer(t *testing.T) (*httptest.Server, *atomic.Int64)
- publicLookup · function · L37-L39 — func publicLookup(context.Context, string) ([]netip.Addr, error)
- runtimeGuardServer · function · L41-L55 — func runtimeGuardServer(t *testing.T) (*Manager, *Server)
- completeOnce · function · L57-L65 — func completeOnce(p llm.Provider) error
- saveProfileRequest · function · L67-L72 — func saveProfileRequest(s *Server, profile map[string]any) *httptest.ResponseRecorder
- TestLLMRuntimeRefusesGuardedBaseURL · function · L78-L118 — func TestLLMRuntimeRefusesGuardedBaseURL(t *testing.T)
- TestLLMRuntimeKeepsAllowedLocalServers · function · L124-L173 — func TestLLMRuntimeKeepsAllowedLocalServers(t *testing.T)
- TestLLMRuntimeRefusesGuardedEscalationProfile · function · L177-L188 — func TestLLMRuntimeRefusesGuardedEscalationProfile(t *testing.T)
