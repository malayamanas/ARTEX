# sandbox/mcp.go

- MCPProfile · struct · L28-L34 — MCPProfile
- LoadMCPProfiles · function · L36-L71 — func LoadMCPProfiles(path string) (map[string]MCPProfile, error)
- MCPRequest · struct · L73-L87 — MCPRequest
- MCPTool · struct · L89-L93 — MCPTool
- MCPResponse · struct · L95-L100 — MCPResponse
- MCPRunner · interface · L102-L104 — MCPRunner
- MCP · method · L106-L110 — func (c *Client) MCP(ctx context.Context, taskID string, req MCPRequest) (MCPResponse, error)
- handleMCP · method · L112-L149 — func (rs *RunnerServer) handleMCP(w http.ResponseWriter, r *http.Request)
