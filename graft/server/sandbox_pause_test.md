# server/sandbox_pause_test.go

- TestSandboxToolTimeoutDoesNotPauseTask · function · L20-L50 — func TestSandboxToolTimeoutDoesNotPauseTask(t *testing.T)
- TestSandboxCanceledRunDoesNotPauseTask · function · L52-L76 — func TestSandboxCanceledRunDoesNotPauseTask(t *testing.T)
- newSandboxPauseTestTask · function · L78-L108 — func newSandboxPauseTestTask(t *testing.T) (*Manager, *Server, *Task)
- TestSandboxFailurePersistsPauseAndCanResume · function · L110-L138 — func TestSandboxFailurePersistsPauseAndCanResume(t *testing.T)
- TestSandboxTransportTimeoutKeepsRunnerCause · function · L143-L165 — func TestSandboxTransportTimeoutKeepsRunnerCause(t *testing.T)
- TestSandboxHTTPTransportTimeoutKeepsRunnerCause · function · L169-L200 — func TestSandboxHTTPTransportTimeoutKeepsRunnerCause(t *testing.T)
- httpTimeoutRunner · struct · L202-L205 — httpTimeoutRunner
- Exec · method · L207-L222 — func (r *httpTimeoutRunner) Exec(ctx context.Context, taskID string, req sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L224-L224 — func (r *httpTimeoutRunner) CancelExec(context.Context, string, string) error
- TestSandboxExpiredDeadlineDoesNotPauseTask · function · L228-L246 — func TestSandboxExpiredDeadlineDoesNotPauseTask(t *testing.T)
- TestSandboxFailureStaysPausedWhenPersistenceFails · function · L248-L264 — func TestSandboxFailureStaysPausedWhenPersistenceFails(t *testing.T)
- TestSandboxLegacyPauseCanResumeButQueueCannot · function · L266-L294 — func TestSandboxLegacyPauseCanResumeButQueueCannot(t *testing.T)
- TestSandboxFailureHonorsExistingControlBarriers · function · L296-L339 — func TestSandboxFailureHonorsExistingControlBarriers(t *testing.T)
