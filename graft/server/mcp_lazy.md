# server/mcp_lazy.go

- mcpClients · struct · L24-L28 — mcpClients
- add · method · L31-L42 — func (c *mcpClients) add(cl io.Closer) bool
- closeAll · method · L44-L52 — func (c *mcpClients) closeAll()
- lazyMCP · struct · L57-L70 — lazyMCP
- newLazyMCP · function · L74-L88 — func newLazyMCP(ctx context.Context, pg *db.DB, m *db.MCPServer, priv ExecPrivilege, clients *mcpClients) *lazyMCP
- currentMCP · function · L92-L103 — func currentMCP(pg *db.DB, m *db.MCPServer) *db.MCPServer
- open · method · L107-L115 — func (l *lazyMCP) open(retry bool) ([]string, bool)
- dial · method · L117-L161 — func (l *lazyMCP) dial() bool
- lazyMCPTool · struct · L166-L169 — lazyMCPTool
- newLazyMCPTool · function · L171-L183 — func newLazyMCPTool(t db.MCPTool) *lazyMCPTool
- current · method · L185-L190 — func (t *lazyMCPTool) current() actool.CoreTool
- Description · method · L192-L192 — func (t *lazyMCPTool) Description() string
- InputSchema · method · L193-L193 — func (t *lazyMCPTool) InputSchema() map[string]any
- Call · method · L195-L197 — func (t *lazyMCPTool) Call(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (actool.Result, error)
- mcpDownNote · function · L201-L203 — func mcpDownNote(server string) string
