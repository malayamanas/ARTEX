# web/src/app/(main)/chat/_state/draft-chat.reducer.ts

- DraftChatRequest · type · L11-L11 — type DraftChatRequest = "send" | "upload";
- DraftChatForm · type · L13-L18 — type DraftChatForm = { agentKey: string; /** null = the default LLM profile. */ llmProfileId: number | null; input: string; };
- DraftChatState · type · L20-L28 — type DraftChatState = { form: DraftChatForm; /** * `send` creates the conversation and sends the first message; `upload` creates it * and uploads the picked files. Both stay pending on success, because the parent * switches to the new conversation; only a failure finishes them. */ requests: Requests<DraftChatRequest>; };
- DraftChatAction · type · L30-L41 — type DraftChatAction = | RequestAction<DraftChatRequest> | { type: "agentChanged"; agentKey: string } /** The agent list or the sidebar filter changed: keep, default or fall back the picked agent. */ | { type: "agentDefaultsChanged"; agents: readonly AgentFilterOption[]; defaultAgentKey: string | null; filterChanged: boolean; } | { type: "llmProfileChanged"; llmProfileId: number | null } | { type: "inputChanged"; input: string };
- patchForm · function · L48-L53 — function patchForm(state: DraftChatState, patch: Partial<DraftChatForm>): DraftChatState
- draftChatReducer · function · L55-L76 — function draftChatReducer(state: DraftChatState, action: DraftChatAction): DraftChatState
