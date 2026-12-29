# agent/sandbox_worker_replaced_test.go

- failingBashRunner · struct · L15-L15 — failingBashRunner
- Exec · method · L17-L19 — func (r *failingBashRunner) Exec(context.Context, string, sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L21-L21 — func (r *failingBashRunner) CancelExec(context.Context, string, string) error
- TestBashOnAReplacedWorkerIsAFailedCommandNotAnOutage · function · L26-L56 — func TestBashOnAReplacedWorkerIsAFailedCommandNotAnOutage(t *testing.T)
