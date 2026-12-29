# server/mcp_sandbox.go

- isMCPNoRuntimeProfileErr · function · L24-L29 — func isMCPNoRuntimeProfileErr(err error) bool
- isMCPUnconfiguredErr · function · L31-L35 — func isMCPUnconfiguredErr(errStr string) bool
- syncMCPToolCache · function · L41-L59 — func syncMCPToolCache(save func(int64, []db.MCPTool) error, m *db.MCPServer, ts []actool.CoreTool) bool
- handleMCPToolsListError · function · L64-L90 — func handleMCPToolsListError( m *db.MCPServer, err error, updateHealth func(int64, bool, string) error, logFail func(name, stage string, err error), logSkip func(format string, args ...any), )
- taskMCPClient · struct · L92-L99 — taskMCPClient
- connectTaskMCP · function · L101-L122 — func connectTaskMCP(ctx context.Context, m *db.MCPServer) (mcpClient, error)
- Close · method · L126-L126 — func (c *taskMCPClient) Close() error
- request · method · L128-L154 — func (c *taskMCPClient) request(ctx context.Context, req sandbox.MCPRequest) (sandbox.MCPResponse, error)
- Tools · method · L156-L186 — func (c *taskMCPClient) Tools(ctx context.Context) ([]actool.CoreTool, error)
