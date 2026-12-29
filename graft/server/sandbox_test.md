# server/sandbox_test.go

- stubSandboxClient · struct · L22-L32 — stubSandboxClient
- Health · method · L34-L38 — func (c *stubSandboxClient) Health(context.Context) (sandbox.HealthResponse, error)
- Exec · method · L39-L49 — func (c *stubSandboxClient) Exec(ctx context.Context, taskID string, req sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L50-L50 — func (c *stubSandboxClient) CancelExec(context.Context, string, string) error
- Kill · method · L51-L56 — func (c *stubSandboxClient) Kill(_ context.Context, taskID string) (sandbox.KillResponse, error)
- Delete · method · L57-L62 — func (c *stubSandboxClient) Delete(_ context.Context, taskID string) (sandbox.DeleteResponse, error)
- TestSandboxRequiredRoutesBashAndPausesWhenRunnerDown · function · L64-L105 — func TestSandboxRequiredRoutesBashAndPausesWhenRunnerDown(t *testing.T)
- TestSandboxRequiredRefusesTaskStartWhenRunnerDown · function · L107-L131 — func TestSandboxRequiredRefusesTaskStartWhenRunnerDown(t *testing.T)
- TestSandboxOffLogsLoudBanner · function · L133-L142 — func TestSandboxOffLogsLoudBanner(t *testing.T)
- TestSandboxCustomCommandRoutesThroughRunner · function · L144-L166 — func TestSandboxCustomCommandRoutesThroughRunner(t *testing.T)
- TestSandboxSharedBrowserBlocksNonScopeNavigation · function · L172-L228 — func TestSandboxSharedBrowserBlocksNonScopeNavigation(t *testing.T)
- TestTaskSandboxRunInfoIncludesCompanyScope · function · L234-L290 — func TestTaskSandboxRunInfoIncludesCompanyScope(t *testing.T)
- TestSandboxCustomScriptToolAvoidsArgvE2BIG · function · L295-L350 — func TestSandboxCustomScriptToolAvoidsArgvE2BIG(t *testing.T)
- TestSandboxCustomScriptToolIgnoresPlantedWorkspaceModule · function · L356-L417 — func TestSandboxCustomScriptToolIgnoresPlantedWorkspaceModule(t *testing.T)
