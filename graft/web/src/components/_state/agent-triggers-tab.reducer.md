# web/src/components/_state/agent-triggers-tab.reducer.ts

- TriggerForm · type · L4-L19 — type TriggerForm = { onInterval: boolean; intervalSec: string; onFinding: boolean; onGoalMet: boolean; onTaskTimeout: boolean; onToolCall: boolean; onTaskCreate: boolean; intervalMsg: string; findingMsg: string; goalMsg: string; taskTimeoutMsg: string; toolCallMsg: string; taskCreateMsg: string; toolNames: string[]; };
- TriggerEditor · type · L21-L25 — type TriggerEditor = { /** null = create mode; otherwise the id of the trigger being edited. */ editingId: number | null; form: TriggerForm; };
- AgentTriggersTabState · type · L27-L31 — type AgentTriggersTabState = { /** Typed max concurrency, saved on blur; null = show the policy's value. */ maxParallelDraft: string | null; editor: TriggerEditor; };
- AgentTriggersTabAction · type · L33-L38 — type AgentTriggersTabAction = | { type: "maxParallelChanged"; draft: string | null } | { type: "formFieldChanged"; patch: Partial<TriggerForm> } | { type: "toolNameToggled"; key: string } | { type: "formReset" } | { type: "editStarted"; trigger: AgentTrigger };
- formOf · function · L62-L80 — function formOf(trg: AgentTrigger): TriggerForm
- setForm · function · L82-L84 — function setForm(state: AgentTriggersTabState, form: TriggerForm): AgentTriggersTabState
- agentTriggersTabReducer · function · L86-L108 — function agentTriggersTabReducer( state: AgentTriggersTabState, action: AgentTriggersTabAction, ): AgentTriggersTabState
