# agent/sandbox_bash_timeout_test.go

- timeoutRecordingRunner · struct · L15-L18 — timeoutRecordingRunner
- Exec · method · L20-L25 — func (r *timeoutRecordingRunner) Exec(_ context.Context, _ string, req sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L27-L27 — func (r *timeoutRecordingRunner) CancelExec(context.Context, string, string) error
- TestSandboxBashAppliesTheStatedDefaultTimeout · function · L32-L71 — func TestSandboxBashAppliesTheStatedDefaultTimeout(t *testing.T)
