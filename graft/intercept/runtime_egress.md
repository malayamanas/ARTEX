# intercept/runtime_egress.go

- workerExemptionsKey · struct · L23-L23 — workerExemptionsKey
- runtimeEgressKey · struct · L25-L25 — runtimeEgressKey
- WithRuntimeEgress · function · L32-L34 — func WithRuntimeEgress(ctx context.Context) context.Context
- WithWorkerCommandExemptions · function · L41-L50 — func WithWorkerCommandExemptions(ctx context.Context, endpoints ...string) context.Context
- SetWorkerCommandExemptions · method · L58-L62 — func (i *Interceptor) SetWorkerCommandExemptions(f func() []string)
- ADBEndpointsFromEnv · function · L66-L68 — func ADBEndpointsFromEnv() []string
- ParseADBEndpoints · function · L75-L83 — func ParseADBEndpoints(raw string) []string
- IsADBEndpoint · function · L88-L107 — func IsADBEndpoint(raw string) bool
- workerCommandTool · function · L112-L121 — func workerCommandTool(tool string, input []byte) bool
- runtimeEgressOwnsCall · function · L126-L132 — func runtimeEgressOwnsCall(ctx context.Context, tool string, input []byte) bool
- runtimeEgressMayOwnCall · method · L138-L171 — func (i *Interceptor) runtimeEgressMayOwnCall(ctx context.Context, scope TargetScope) (bool, TargetResult)
- ownProxyHostsKey · struct · L173-L173 — ownProxyHostsKey
- WithOwnProxyHosts · function · L179-L181 — func WithOwnProxyHosts(ctx context.Context, hosts func(taskID int64) []string) context.Context
- ownProxyExemptions · function · L188-L202 — func ownProxyExemptions(ctx context.Context, ref db.TargetScopeRef) []string
- workerCommandExemptions · method · L208-L238 — func (i *Interceptor) workerCommandExemptions(ctx context.Context, ref db.TargetScopeRef) []string
- normalizeWorkerExemptionKeys · function · L240-L250 — func normalizeWorkerExemptionKeys(entries []string) []string
- workerExemptionKey · function · L257-L303 — func workerExemptionKey(raw string) (string, bool)
