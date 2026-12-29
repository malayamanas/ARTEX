# agent/bash_preempt_test.go

- blockingBashRunner · struct · L19-L29 — blockingBashRunner
- Exec · method · L31-L55 — func (r *blockingBashRunner) Exec(ctx context.Context, _ string, req sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L57-L67 — func (r *blockingBashRunner) CancelExec(_ context.Context, _ string, execID string) error
- TestBashToolPreemptionUsesCancelExecPreservesPartialOutputAndDigest · function · L69-L150 — func TestBashToolPreemptionUsesCancelExecPreservesPartialOutputAndDigest(t *testing.T)
- TestBashToolPreemptionFallsBackCleanlyWhenCancelExecFails · function · L152-L199 — func TestBashToolPreemptionFallsBackCleanlyWhenCancelExecFails(t *testing.T)
- fakeLocalBashCoreTool · struct · L201-L204 — fakeLocalBashCoreTool
- Name · method · L206-L206 — func (f *fakeLocalBashCoreTool) Name() string
- Call · method · L207-L209 — func (f *fakeLocalBashCoreTool) Call(ctx context.Context, input json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
- TestLocalBashConcurrentCallsStayIsolatedAndPanicUnregisters · function · L211-L361 — func TestLocalBashConcurrentCallsStayIsolatedAndPanicUnregisters(t *testing.T)
- TestBashToolShowsTheCommandToTheProxy · function · L365-L382 — func TestBashToolShowsTheCommandToTheProxy(t *testing.T)
