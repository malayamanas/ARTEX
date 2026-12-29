# intercept/risk.go

- RiskReport · struct · L17-L21 — RiskReport
- riskLevel · function · L29-L37 — func riskLevel(score int) string
- riskSignal · struct · L39-L43 — riskSignal
- reSignal · function · L45-L48 — func reSignal(reason string, points int, pattern string) riskSignal
- writesFile · function · L75-L90 — func writesFile(cmd string) bool
- isJSONObject · function · L111-L114 — func isJSONObject(input json.RawMessage) bool
- firstNonEmpty · function · L116-L123 — func firstNonEmpty(vals ...string) string
- shellSendEffective · function · L132-L180 — func shellSendEffective(f declaredInput) (rendered string, opaque bool)
- EffectiveCommand · function · L185-L206 — func EffectiveCommand(tool string, input json.RawMessage) string
- ScoreRisk · function · L212-L268 — func ScoreRisk(tool string, input json.RawMessage) RiskReport
- scoreShell · function · L277-L279 — func scoreShell(cmd string, parseShell bool) RiskReport
- scoreShellViews · function · L281-L330 — func scoreShellViews(initial []string, parseShell bool) RiskReport
- extractRiskNestedShellPayloads · function · L335-L451 — func extractRiskNestedShellPayloads(f *shsyntax.File) []string
- riskReport · function · L453-L456 — func riskReport(score int, reasons []string) RiskReport
