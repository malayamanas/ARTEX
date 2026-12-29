# agent/sandbox_deny_test.go

- TestSandboxEgressPolicyAppliesDenyRules · function · L15-L42 — func TestSandboxEgressPolicyAppliesDenyRules(t *testing.T)
- TestSandboxEgressPolicyFailsClosedOnBadDenyRule · function · L46-L56 — func TestSandboxEgressPolicyFailsClosedOnBadDenyRule(t *testing.T)
- TestSandboxEgressPolicyRefreshesDenyRules · function · L60-L88 — func TestSandboxEgressPolicyRefreshesDenyRules(t *testing.T)
- denyCaptureRunner · struct · L90-L92 — denyCaptureRunner
- Exec · method · L94-L97 — func (r *denyCaptureRunner) Exec(_ context.Context, _ string, req sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L99-L99 — func (r *denyCaptureRunner) CancelExec(context.Context, string, string) error
- TestExecInSandboxPassesRefreshedDenyRules · function · L104-L130 — func TestExecInSandboxPassesRefreshedDenyRules(t *testing.T)
