# agent/toolrag_test.go

- ragTool · function · L13-L19 — func ragTool(name, desc string, params ...string) actool.CoreTool
- ragCatalog · function · L22-L34 — func ragCatalog(n int) []actool.CoreTool
- ragNames · function · L36-L41 — func ragNames(tools []actool.CoreTool) (out []string)
- TestToolRAGRanksInjectionAboveScan · function · L45-L57 — func TestToolRAGRanksInjectionAboveScan(t *testing.T)
- TestToolRAGCoreKeptAndKRespected · function · L59-L80 — func TestToolRAGCoreKeptAndKRespected(t *testing.T)
- TestToolRAGNeverSelectsUnboundOrDisabled · function · L84-L114 — func TestToolRAGNeverSelectsUnboundOrDisabled(t *testing.T)
- TestToolRAGFallbacks · function · L116-L130 — func TestToolRAGFallbacks(t *testing.T)
- TestToolRAGDeterministic · function · L132-L148 — func TestToolRAGDeterministic(t *testing.T)
- TestToolRAGKeepsExecutionAndOperatorTools · function · L153-L203 — func TestToolRAGKeepsExecutionAndOperatorTools(t *testing.T)
- TestToolRAGKeepsHarnessSkillAndDeferred · function · L207-L223 — func TestToolRAGKeepsHarnessSkillAndDeferred(t *testing.T)
