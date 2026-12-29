# web/src/app/(main)/function/tasks/detail/_state/task-llm-control.reducer.ts

- TaskLLMDraft · type · L11-L15 — type TaskLLMDraft = { profileIDs: string[]; rotate: boolean; activeProfileID: string; };
- TaskLLMControlState · type · L17-L21 — type TaskLLMControlState = { open: boolean; draft: TaskLLMDraft; requests: Requests<"save">; };
- TaskLLMControlAction · type · L23-L29 — type TaskLLMControlAction = | RequestAction<"save"> | { type: "openChanged"; open: boolean } | { type: "draftReset"; draft: TaskLLMDraft } | { type: "profileIDsChanged"; profileIDs: string[] } | { type: "rotateChanged"; rotate: boolean } | { type: "activeProfileChanged"; activeProfileID: string };
- initTaskLLMControlState · function · L31-L33 — function initTaskLLMControlState(draft: TaskLLMDraft): TaskLLMControlState
- taskLLMControlReducer · function · L35-L54 — function taskLLMControlReducer(state: TaskLLMControlState, action: TaskLLMControlAction): TaskLLMControlState
