# web/src/app/(main)/function/tasks/detail/_state/task-intercept-rules-card.reducer.ts

- InterceptRuleForm · type · L11-L16 — type InterceptRuleForm = { action: AssetInterceptAction; kind: AssetInterceptKind; pattern: string; note: string; };
- InterceptRuleEditor · type · L19-L19 — type InterceptRuleEditor = InterceptRuleForm & { id: number | null };
- TaskInterceptRulesCardState · type · L21-L27 — type TaskInterceptRulesCardState = { rules: AssetInterceptRule[]; form: InterceptRuleForm; editor: InterceptRuleEditor; /** Add and inline save share one busy flag and error line. */ requests: Requests<"save">; };
- TaskInterceptRulesCardAction · type · L29-L39 — type TaskInterceptRulesCardAction = | RequestAction<"save"> | { type: "rulesLoaded"; rules: AssetInterceptRule[] } | { type: "formChanged"; patch: Partial<InterceptRuleForm> } | { type: "editorChanged"; patch: Partial<InterceptRuleForm> } | { type: "ruleAdded" } | { type: "ruleSaved" } | { type: "editStarted"; rule: AssetInterceptRule } | { type: "editCancelled" } | { type: "ruleRemoved"; id: number } | { type: "ruleToggled"; id: number };
- taskInterceptRulesCardReducer · function · L48-L87 — function taskInterceptRulesCardReducer( state: TaskInterceptRulesCardState, action: TaskInterceptRulesCardAction, ): TaskInterceptRulesCardState
