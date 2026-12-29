# web/src/app/(main)/system/mcp/page.tsx

- MCPPage · function · L33-L567 — function MCPPage()
- reload · function · L106-L110 — reload = ()
- setF · function · L117-L120 — function setF(patch: Partial<FormState>)
- parseEnv · function · L122-L134 — function parseEnv(text: string): Record<string, string>
- envToText · function · L135-L139 — function envToText(env: Record<string, string> | undefined): string
- openAdd · function · L141-L144 — function openAdd()
- openEdit · function · L146-L162 — function openEdit(s: MCPServer)
- saveForm · function · L179-L226 — function saveForm()
- removeServer · function · L238-L248 — async function removeServer(s: MCPServer)
- toggleEnabled · function · L250-L258 — async function toggleEnabled(s: MCPServer)
- canToggleVisibility · function · L260-L261 — canToggleVisibility = (serverId: number, on: boolean)
- toggleVisibility · function · L262-L276 — async function toggleVisibility(serverId: number, agentId: string, agentName: string)
- renderForm · function · L278-L384 — function renderForm()
- renderTools · function · L386-L418 — function renderTools()
