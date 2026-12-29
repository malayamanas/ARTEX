# agent/sandbox_deny_unavailable_test.go

- countingRunner · struct · L13-L13 — countingRunner
- Exec · method · L15-L18 — func (r *countingRunner) Exec(context.Context, string, sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L20-L20 — func (r *countingRunner) CancelExec(context.Context, string, string) error
- TestSandboxRunInfoFailsClosedWhenDenyRulesCannotBeRead · function · L25-L91 — func TestSandboxRunInfoFailsClosedWhenDenyRulesCannotBeRead(t *testing.T)
