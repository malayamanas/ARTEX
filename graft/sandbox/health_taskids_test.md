# sandbox/health_taskids_test.go

- stubTaskIDBackend · struct · L13-L15 — stubTaskIDBackend
- Ping · method · L17-L17 — func (s *stubTaskIDBackend) Ping(context.Context) error
- Recover · method · L18-L18 — func (s *stubTaskIDBackend) Recover(context.Context) (int, error)
- WorkerCount · method · L19-L19 — func (s *stubTaskIDBackend) WorkerCount() int
- TaskIDs · method · L20-L20 — func (s *stubTaskIDBackend) TaskIDs() []string
- Exec · method · L21-L23 — func (s *stubTaskIDBackend) Exec(context.Context, string, ExecRequest) (ExecResponse, error)
- CancelExec · method · L24-L24 — func (s *stubTaskIDBackend) CancelExec(context.Context, string, string) error
- Kill · method · L25-L25 — func (s *stubTaskIDBackend) Kill(context.Context, string) error
- Delete · method · L26-L26 — func (s *stubTaskIDBackend) Delete(context.Context, string) error
- TestRunnerHealthReportsTrackedTaskIDs · function · L28-L52 — func TestRunnerHealthReportsTrackedTaskIDs(t *testing.T)
- TestDockerAndKubeBackendTaskIDsSorted · function · L54-L77 — func TestDockerAndKubeBackendTaskIDsSorted(t *testing.T)
- TestIdleReapDelayedDelete · function · L81-L148 — func TestIdleReapDelayedDelete(t *testing.T)
- TestIdleReapGenerationSurvivesRecovery · function · L150-L195 — func TestIdleReapGenerationSurvivesRecovery(t *testing.T)
- TestIdleReapRecoverResidualResources · function · L197-L244 — func TestIdleReapRecoverResidualResources(t *testing.T)
- TestIdleReapFailedRecoveryNotAuthoritative · function · L246-L283 — func TestIdleReapFailedRecoveryNotAuthoritative(t *testing.T)
