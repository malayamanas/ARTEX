# agent/probe_contract_test.go

- contractShop · function · L16-L131 — func contractShop(t *testing.T) *probeShop
- contractRequest · function · L133-L142 — func contractRequest(s *probeShop, path, body string, extra map[string]any) map[string]any
- contractLabels · function · L145-L151 — func contractLabels(rows []*contractRow) string
- TestProbeBodyContract · function · L153-L212 — func TestProbeBodyContract(t *testing.T)
- TestProbeBodyContractAnswers · function · L216-L245 — func TestProbeBodyContractAnswers(t *testing.T)
- TestProbeBodyContractNested · function · L247-L260 — func TestProbeBodyContractNested(t *testing.T)
- TestProbeBodyContractRefuses · function · L263-L301 — func TestProbeBodyContractRefuses(t *testing.T)
- TestProbeBodyContractStops · function · L303-L322 — func TestProbeBodyContractStops(t *testing.T)
- TestProbeBodyContractHidesSecrets · function · L325-L339 — func TestProbeBodyContractHidesSecrets(t *testing.T)
- TestProbeBodyContractEdgeCases · function · L341-L651 — func TestProbeBodyContractEdgeCases(t *testing.T)
