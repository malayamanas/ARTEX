# web/src/app/(main)/system/agents/_state/create-agent-dialog.reducer.ts

- CreateAgentForm · type · L1-L5 — type CreateAgentForm = { key: string; name: string; description: string; };
- CreateAgentDialogState · type · L7-L10 — type CreateAgentDialogState = { open: boolean; form: CreateAgentForm; };
- CreateAgentDialogAction · type · L12-L15 — type CreateAgentDialogAction = | { type: "openChanged"; open: boolean } | { type: "formFieldChanged"; patch: Partial<CreateAgentForm> } | { type: "created" };
- createAgentDialogReducer · function · L24-L36 — function createAgentDialogReducer( state: CreateAgentDialogState, action: CreateAgentDialogAction, ): CreateAgentDialogState
