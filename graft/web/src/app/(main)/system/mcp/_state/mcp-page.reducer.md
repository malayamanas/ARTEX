# web/src/app/(main)/system/mcp/_state/mcp-page.reducer.ts

- Transport · type · L4-L4 — type Transport = "stdio" | "http" | "sse";
- FormState · type · L5-L14 — type FormState = { name: string; transport: Transport; command: string; args: string; url: string; env: string; insecure: boolean; timeoutSeconds: string; };
- MCPEditorTab · type · L26-L26 — type MCPEditorTab = "config" | "tools";
- ServerEditor · type · L28-L34 — type ServerEditor = { open: boolean; /** Server being edited; null = add mode. */ editing: MCPServer | null; tab: MCPEditorTab; form: FormState; };
- MCPPageState · type · L36-L38 — type MCPPageState = { editor: ServerEditor; };
- MCPPageAction · type · L40-L44 — type MCPPageAction = | { type: "newServerOpened" } | { type: "editServerOpened"; server: MCPServer; form: FormState } | { type: "editorChanged"; patch: Partial<Pick<ServerEditor, "open" | "tab">> } | { type: "formFieldChanged"; patch: Partial<FormState> };
- mcpPageReducer · function · L50-L61 — function mcpPageReducer(state: MCPPageState, action: MCPPageAction): MCPPageState
