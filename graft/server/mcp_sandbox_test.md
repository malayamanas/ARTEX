# server/mcp_sandbox_test.go

- testTaskMCPRunner · struct · L20-L24 — testTaskMCPRunner
- TestTaskMCPRefreshesScopeOnEveryRequest · function · L26-L58 — func TestTaskMCPRefreshesScopeOnEveryRequest(t *testing.T)
- Exec · method · L60-L62 — func (r *testTaskMCPRunner) Exec(context.Context, string, sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L63-L63 — func (r *testTaskMCPRunner) CancelExec(context.Context, string, string) error
- MCP · method · L64-L75 — func (r *testTaskMCPRunner) MCP(ctx context.Context, id string, req sandbox.MCPRequest) (sandbox.MCPResponse, error)
- TestTaskMCPPausesOnlyForRunnerOutages · function · L77-L133 — func TestTaskMCPPausesOnlyForRunnerOutages(t *testing.T)
- TestTaskMCPRequestDeadlineDoesNotPause · function · L135-L162 — func TestTaskMCPRequestDeadlineDoesNotPause(t *testing.T)
- TestTaskMCPUsesOnlyAdministratorRuntimeIdentity · function · L164-L210 — func TestTaskMCPUsesOnlyAdministratorRuntimeIdentity(t *testing.T)
- TestTaskMCPCarriesCurrentDenyRules · function · L214-L247 — func TestTaskMCPCarriesCurrentDenyRules(t *testing.T)
