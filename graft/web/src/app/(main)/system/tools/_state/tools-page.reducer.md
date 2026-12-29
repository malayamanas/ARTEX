# web/src/app/(main)/system/tools/_state/tools-page.reducer.ts

- ToolsPageEditing · type · L3-L6 — type ToolsPageEditing = { selectedKey: string | null; customEdit: Tool | "new" | null; };
- ToolsPageState · type · L8-L11 — type ToolsPageState = { query: string; editing: ToolsPageEditing; };
- ToolsPageAction · type · L13-L18 — type ToolsPageAction = | { type: "queryChanged"; query: string } | { type: "toolOpened"; tool: Tool } | { type: "customToolCreateStarted" } | { type: "toolEditorClosed" } | { type: "customEditorClosed" };
- setEditing · function · L25-L31 — function setEditing(state: ToolsPageState, patch: Partial<ToolsPageEditing>): ToolsPageState
- toolsPageReducer · function · L33-L48 — function toolsPageReducer(state: ToolsPageState, action: ToolsPageAction): ToolsPageState
