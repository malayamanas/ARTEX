# server/llm_affinity_test.go

- TestAffinityInputCompatibility · function · L15-L46 — func TestAffinityInputCompatibility(t *testing.T)
- legacyAffinityServer · function · L48-L84 — func legacyAffinityServer(t *testing.T, mode string) (*Server, int64)
- legacyAffinitySave · function · L86-L95 — func legacyAffinitySave(t *testing.T, s *Server, format string) *httptest.ResponseRecorder
- TestLegacyLLMSaveAppliesPersistedAffinity · function · L97-L138 — func TestLegacyLLMSaveAppliesPersistedAffinity(t *testing.T)
- TestProfileAffinityAPICompatibility · function · L140-L195 — func TestProfileAffinityAPICompatibility(t *testing.T)
- TestLegacyLLMProtocolChangeValidatesPersistedAffinity · function · L197-L233 — func TestLegacyLLMProtocolChangeValidatesPersistedAffinity(t *testing.T)
- TestProfileAffinityReadFailureStatus · function · L235-L266 — func TestProfileAffinityReadFailureStatus(t *testing.T)
- TestEnvAffinityDefaultsOff · function · L268-L296 — func TestEnvAffinityDefaultsOff(t *testing.T)
