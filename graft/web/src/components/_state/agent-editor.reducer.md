# web/src/components/_state/agent-editor.reducer.ts

- AgentEditorForm · type · L6-L18 — type AgentEditorForm = { prompt: string; maxTurns: string; runSecs: string; /** "" = follow (unbound); otherwise a profile id string. */ llmProfileId: string; webSearch: boolean; interactiveShell: boolean; wrapup: string; wrapupTurns: string; ttWrapup: string; ttTurns: string; };
- AgentEditorVersionDialogs · type · L21-L24 — type AgentEditorVersionDialogs = { viewing: PromptVersion | null; diffing: PromptVersion | null; };
- AgentEditorState · type · L26-L33 — type AgentEditorState = { agentId?: string; form: AgentEditorForm; /** Last values accepted from the server; a form field that differs from it is an unsaved edit. */ base: AgentEditorForm; versionDialogs: AgentEditorVersionDialogs; preview: string; };
- AgentEditorAction · type · L35-L44 — type AgentEditorAction = | { type: "agentLoaded"; detail: AgentDetail } | { type: "formFieldChanged"; patch: Partial<AgentEditorForm> } | { type: "variableInserted"; name: string } | { type: "previewRendered"; text: string } /** The server accepted (or reset) these submitted values; the next load may replace them. */ | { type: "formSubmitted"; submitted: Partial<AgentEditorForm> } | { type: "versionDialogsChanged"; patch: Partial<AgentEditorVersionDialogs> } | { type: "viewedVersionCompared" } | { type: "viewedVersionLoaded" };
- formOf · function · L59-L74 — function formOf(d: AgentDetail): AgentEditorForm
- createAgentEditorState · function · L76-L79 — function createAgentEditorState(detail?: AgentDetail): AgentEditorState
- agentEditorReducer · function · L81-L115 — function agentEditorReducer(state: AgentEditorState, action: AgentEditorAction): AgentEditorState
