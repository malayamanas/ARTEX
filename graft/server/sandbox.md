# server/sandbox.go

- SandboxClient · interface · L20-L26 — SandboxClient
- pauseTaskForSandboxFailure · method · L30-L46 — func (s *Server) pauseTaskForSandboxFailure(taskID string, runnerErr error)
- WithSandbox · function · L50-L55 — func WithSandbox(client SandboxClient, mode string) Option
- LogSandboxOffBanner · function · L59-L66 — func LogSandboxOffBanner()
- checkSandboxReady · method · L70-L87 — func (s *Server) checkSandboxReady(ctx context.Context) error
- releaseTaskSandbox · method · L92-L106 — func (s *Server) releaseTaskSandbox(ctx context.Context, taskID string) error
- taskSandboxRunInfo · function · L110-L166 — func taskSandboxRunInfo(pg *db.DB, dataDir, taskID string) agent.SandboxRunInfo
- taskSandboxRunInfoChecked · function · L171-L173 — func taskSandboxRunInfoChecked(pg *db.DB, dataDir, taskID string) (agent.SandboxRunInfo, error)
- taskSandboxRunInfoCheckedContext · function · L175-L385 — func taskSandboxRunInfoCheckedContext(ctx context.Context, pg *db.DB, dataDir, taskID string) (agent.SandboxRunInfo, error)
- emptyEgressScopeWarning · function · L392-L401 — func emptyEgressScopeWarning(pg *db.DB, tid int64, info agent.SandboxRunInfo) string
