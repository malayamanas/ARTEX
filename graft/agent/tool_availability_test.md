# agent/tool_availability_test.go

- ctxShellRunner · struct · L20-L24 — ctxShellRunner
- Exec · method · L26-L31 — func (f *ctxShellRunner) Exec(ctx context.Context, taskID string, req sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L33-L33 — func (f *ctxShellRunner) CancelExec(context.Context, string, string) error
- recordedCalls · method · L35-L39 — func (f *ctxShellRunner) recordedCalls() int
- resetToolAvailability · function · L41-L49 — func resetToolAvailability(taskIDs ...string)
- fakeToolPATH · function · L51-L66 — func fakeToolPATH(t *testing.T, names ...string)
- TestRenderToolAvailability · function · L68-L99 — func TestRenderToolAvailability(t *testing.T)
- TestToolAvailabilitySandboxProbe · function · L101-L164 — func TestToolAvailabilitySandboxProbe(t *testing.T)
- TestToolAvailabilityProbeFailureNotCached · function · L166-L236 — func TestToolAvailabilityProbeFailureNotCached(t *testing.T)
- TestToolAvailabilityLocalMode · function · L238-L256 — func TestToolAvailabilityLocalMode(t *testing.T)
- TestToolAvailabilityProbeDoesNotNotifyUnavailableRunner · function · L261-L289 — func TestToolAvailabilityProbeDoesNotNotifyUnavailableRunner(t *testing.T)
- TestToolAvailabilitySandboxRequiresContext · function · L293-L305 — func TestToolAvailabilitySandboxRequiresContext(t *testing.T)
- TestToolAvailabilityProbeSetsCallerDeadline · function · L310-L334 — func TestToolAvailabilityProbeSetsCallerDeadline(t *testing.T)
- TestToolAvailabilityProbeDeadlineNotCached · function · L339-L370 — func TestToolAvailabilityProbeDeadlineNotCached(t *testing.T)
- TestToolAvailabilityCacheBoundsSandboxEntries · function · L375-L411 — func TestToolAvailabilityCacheBoundsSandboxEntries(t *testing.T)
