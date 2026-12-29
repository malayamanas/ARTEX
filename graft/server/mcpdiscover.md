# server/mcpdiscover.go

- mcpClient · interface · L19-L22 — mcpClient
- connectMCP · function · L25-L46 — func connectMCP(ctx context.Context, m *db.MCPServer, priv ExecPrivilege) (mcpClient, error)
- sandboxBlocksStdioMCP · function · L53-L55 — func sandboxBlocksStdioMCP(m *db.MCPServer) bool
- connectPreparedSharedBrowserMCP · function · L62-L67 — func connectPreparedSharedBrowserMCP(ctx context.Context, m *db.MCPServer, priv ExecPrivilege) (mcpClient, error)
- connectLocalStdioMCP · function · L73-L82 — func connectLocalStdioMCP(ctx context.Context, m *db.MCPServer, priv ExecPrivilege) (mcpClient, error)
- discoverAndCacheMCP · method · L86-L111 — func (s *Server) discoverAndCacheMCP(ctx context.Context, m *db.MCPServer) error
- discoverEmptyMCPsOnStartup · method · L117-L133 — func (s *Server) discoverEmptyMCPsOnStartup()
