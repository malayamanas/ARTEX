# server/assembly.go

- mcpGateKey · function · L30-L32 — func mcpGateKey(name string) string
- wireAgentAugment · function · L41-L361 — func wireAgentAugment(pg *db.DB, skillDir string, hostTools func(context.Context) ([]actool.CoreTool, map[string][]string), priv ExecPrivilege, browser *sharedBrowser, taskProxyFactory ...func(string) (*traffic.BrowserProxy, error))
- logMCPFailure · function · L366-L368 — func logMCPFailure(name, stage string, err error)
- idSet · function · L370-L376 — func idSet(ids []int64) map[int64]bool
- seedPrompts · function · L382-L393 — func seedPrompts(pg *db.DB)
- wireTools · function · L400-L549 — func wireTools(pg *db.DB, domainReg map[string]actool.CoreTool, trafficEnabled ...func() bool)
- contains · function · L551-L553 — func contains(ss []string, v string) bool
- resolveCatalogFallback · function · L563-L591 — func resolveCatalogFallback(ctx context.Context, agentKey string, tools []actool.CoreTool) []actool.CoreTool
- buildDomainReg · function · L603-L610 — func buildDomainReg(as *db.AssetStore) map[string]actool.CoreTool
- domainRegistryFromTools · function · L612-L626 — func domainRegistryFromTools(tools []actool.CoreTool) map[string]actool.CoreTool
- jsonStrSlice · function · L628-L634 — func jsonStrSlice(raw json.RawMessage) []string
- jsonStrMap · function · L636-L642 — func jsonStrMap(raw json.RawMessage) map[string]string
- sharedBrowserAllowedInSandbox · function · L647-L663 — func sharedBrowserAllowedInSandbox(ctx context.Context, m *db.MCPServer) bool
