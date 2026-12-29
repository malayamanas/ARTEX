# sandbox/docker_mcp.go

- mcpContainer · struct · L22-L25 — mcpContainer
- isPlaywrightMCPProfile · function · L30-L33 — func isPlaywrightMCPProfile(p MCPProfile) bool
- captureCASPki · function · L35-L46 — func captureCASPki(certPEM []byte) (string, error)
- playwrightCaptureConfig · function · L48-L56 — func playwrightCaptureConfig(spki string) ([]byte, error)
- writeCapturePlaywrightConfig · method · L61-L71 — func (b *DockerBackend) writeCapturePlaywrightConfig(taskID string, certPEM []byte) error
- MCP · method · L73-L171 — func (b *DockerBackend) MCP(ctx context.Context, taskID string, req MCPRequest) (out MCPResponse, err error)
- mcpContainerEnv · function · L180-L189 — func mcpContainerEnv(proxy string) []string
- ensureMCP · method · L190-L289 — func (b *DockerBackend) ensureMCP(ctx context.Context, tc *taskContainers, name string, m *mcpContainer, p MCPProfile, epoch uint64) (string, error)
- mcpPayloadArgs · function · L292-L301 — func mcpPayloadArgs(raw []byte) []string
- removeMCP · method · L304-L314 — func (b *DockerBackend) removeMCP(ctx context.Context, m *mcpContainer, id string) error
- removeMCPs · method · L317-L329 — func (b *DockerBackend) removeMCPs(ctx context.Context, tc *taskContainers) error
- mcpContainerName · function · L331-L335 — func mcpContainerName(taskID, name string) string
