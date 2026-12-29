# agent/sandbox_never_test.go

- healthStubRunner · struct · L21-L31 — healthStubRunner
- Exec · method · L33-L35 — func (r *healthStubRunner) Exec(context.Context, string, sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L37-L37 — func (r *healthStubRunner) CancelExec(context.Context, string, string) error
- Health · method · L39-L62 — func (r *healthStubRunner) Health(ctx context.Context) (sandbox.HealthResponse, error)
- setHealth · method · L64-L69 — func (r *healthStubRunner) setHealth(resp sandbox.HealthResponse, err error)
- TestSandboxEgressPolicyEnforcesRunnerNeverCIDRsUnderRFC1918Scope · function · L77-L169 — func TestSandboxEgressPolicyEnforcesRunnerNeverCIDRsUnderRFC1918Scope(t *testing.T)
- TestSandboxEgressPolicyPreservesExplicitLoopbackSeamWithoutRunner · function · L175-L218 — func TestSandboxEgressPolicyPreservesExplicitLoopbackSeamWithoutRunner(t *testing.T)
- TestSandboxExecutorNeverCIDRsCachingAndFallback · function · L223-L312 — func TestSandboxExecutorNeverCIDRsCachingAndFallback(t *testing.T)
- TestSandboxExecutorNeverCIDRsCallerCancelDoesNotAbortSharedDiscovery · function · L320-L441 — func TestSandboxExecutorNeverCIDRsCallerCancelDoesNotAbortSharedDiscovery(t *testing.T)
- nonHealthStubRunner · struct · L443-L443 — nonHealthStubRunner
- Exec · method · L445-L447 — func (r *nonHealthStubRunner) Exec(context.Context, string, sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L449-L449 — func (r *nonHealthStubRunner) CancelExec(context.Context, string, string) error
- TestSandboxEgressPolicyFailsClosedUntilRunnerNeverCIDRsDiscovered · function · L456-L880 — func TestSandboxEgressPolicyFailsClosedUntilRunnerNeverCIDRsDiscovered(t *testing.T)
- TestSandboxEgressPolicyDockerBackendNeverCIDRsDiscoveryFailureAndRecovery · function · L887-L1079 — func TestSandboxEgressPolicyDockerBackendNeverCIDRsDiscoveryFailureAndRecovery(t *testing.T)
