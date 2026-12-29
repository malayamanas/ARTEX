# web/src/app/(main)/system/tools/_state/tool-editor.reducer.ts

- ParamRow · type · L8-L16 — type ParamRow = { name: string; type: string; required: boolean; description: string; defaultStr: string; // "" = no default declared scalar: boolean; parentKey?: string; // set when this is a sub-field of an array param's items };
- ToolEditorForm · type · L18-L23 — type ToolEditorForm = { description: string; bound: string[]; enabled: boolean; rows: ParamRow[]; };
- ToolEditorState · type · L25-L29 — type ToolEditorState = { form: ToolEditorForm; /** Server values the form was last filled from; fields that differ are unsaved edits. */ base: ToolEditorForm; };
- ToolEditorAction · type · L31-L35 — type ToolEditorAction = | { type: "toolLoaded"; tool: Tool; rows: ParamRow[] } | { type: "formFieldChanged"; patch: Partial<Pick<ToolEditorForm, "description" | "enabled">> } | { type: "agentToggled"; agent: string } | { type: "rowChanged"; index: number; patch: Partial<ParamRow> };
- formOf · function · L37-L39 — function formOf(tool: Tool, rows: ParamRow[]): ToolEditorForm
- createToolEditorState · function · L41-L44 — function createToolEditorState(tool: Tool, rows: ParamRow[]): ToolEditorState
- toolEditorReducer · function · L46-L64 — function toolEditorReducer(state: ToolEditorState, action: ToolEditorAction): ToolEditorState
