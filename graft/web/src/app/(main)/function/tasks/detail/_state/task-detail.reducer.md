# web/src/app/(main)/function/tasks/detail/_state/task-detail.reducer.ts

- TaskDetailTask · type · L11-L18 — type TaskDetailTask = { /** Null until the first successful load. */ task: Task | null; /** Engine pause state; updated by polling and optimistically by the pause/resume button. */ paused: boolean; /** True once the first load settled (success or failure). */ loaded: boolean; };
- TaskDetailRequest · type · L21-L21 — type TaskDetailRequest = "archive" | "resumePlanning";
- TaskDetailState · type · L23-L29 — type TaskDetailState = { detail: TaskDetailTask; /** Pending intercept approvals for the tab badge (total) and the sessions list (per agent). */ pendingSummary: InterceptPendingSummary; profiles: LLMProfile[]; requests: Requests<TaskDetailRequest>; };
- TaskDetailAction · type · L31-L35 — type TaskDetailAction = | RequestAction<TaskDetailRequest> | { type: "detailChanged"; patch: Partial<TaskDetailTask> } | { type: "pendingSummaryLoaded"; summary: InterceptPendingSummary } | { type: "profilesLoaded"; profiles: LLMProfile[] };
- taskDetailReducer · function · L44-L55 — function taskDetailReducer(state: TaskDetailState, action: TaskDetailAction): TaskDetailState
