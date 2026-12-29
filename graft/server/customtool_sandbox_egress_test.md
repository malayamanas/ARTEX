# server/customtool_sandbox_egress_test.go

- sandboxRequired · function · L20-L25 — func sandboxRequired(t *testing.T)
- canaryServer · function · L29-L48 — func canaryServer(t *testing.T, ip string, h http.HandlerFunc) (*httptest.Server, *atomic.Int32)
- sandboxCtx · function · L50-L54 — func sandboxCtx(domains, cidrs []string) context.Context
- runHTTPSpec · function · L56-L64 — func runHTTPSpec(t *testing.T, ctx context.Context, spec map[string]any) actool.Result
- TestSandboxHTTPToolRefusesOutOfScopeURL · function · L67-L79 — func TestSandboxHTTPToolRefusesOutOfScopeURL(t *testing.T)
- TestSandboxHTTPToolRefusesScopedNameResolvingToLoopback · function · L83-L96 — func TestSandboxHTTPToolRefusesScopedNameResolvingToLoopback(t *testing.T)
- TestSandboxHTTPToolRefusesRedirectOutOfScope · function · L100-L118 — func TestSandboxHTTPToolRefusesRedirectOutOfScope(t *testing.T)
- TestSandboxHTTPToolRefusesOutOfScopeProxy · function · L122-L138 — func TestSandboxHTTPToolRefusesOutOfScopeProxy(t *testing.T)
- TestSandboxHTTPToolAllowsInScopeURL · function · L142-L154 — func TestSandboxHTTPToolAllowsInScopeURL(t *testing.T)
- TestHTTPToolSandboxOffUnchanged · function · L158-L174 — func TestHTTPToolSandboxOffUnchanged(t *testing.T)
- customHTTPToolRow · function · L178-L195 — func customHTTPToolRow(t *testing.T, pg *db.DB, key, rawURL string) *db.Tool
- openToolsPG · function · L197-L212 — func openToolsPG(t *testing.T) *db.DB
- TestCustomHTTPToolNotResolvedForPlanner · function · L216-L240 — func TestCustomHTTPToolNotResolvedForPlanner(t *testing.T)
- TestCustomHTTPToolWorkerSandboxRefusesOutOfScope · function · L244-L269 — func TestCustomHTTPToolWorkerSandboxRefusesOutOfScope(t *testing.T)
- TestSandboxPanelToolsBlockRunnerNeverCIDRs · function · L275-L311 — func TestSandboxPanelToolsBlockRunnerNeverCIDRs(t *testing.T)
- TestSandboxPanelToolsFailClosedUntilRunnerHealthDiscovered · function · L316-L362 — func TestSandboxPanelToolsFailClosedUntilRunnerHealthDiscovered(t *testing.T)
