# web/src/app/(main)/system/intercept/_state/intercept-page.reducer.ts

- RuleForm · type · L5-L17 — type RuleForm = { name: string; enabled: boolean; priority: number; match_target: "tool_name" | "tool_input"; match_type: "string" | "regex" | "argv"; pattern: string; action: InterceptAction; message: string; timeout_enabled: boolean; timeout_seconds: number; timeout_action: "deny" | "allow"; };
- defaultForm · function · L19-L31 — defaultForm = (): RuleForm
- RuleEditor · type · L33-L40 — type RuleEditor = { open: boolean; /** Rule being edited; null = creating a new one. */ editing: InterceptRule | null; form: RuleForm; /** true = JS cannot parse the pattern but it may be valid Go syntax. */ regexWarn: boolean; };
- ScopeDialog · type · L42-L45 — type ScopeDialog = { open: boolean; enabledTools: Set<string>; };
- InterceptPageState · type · L47-L50 — type InterceptPageState = { editor: RuleEditor; scope: ScopeDialog; };
- InterceptPageAction · type · L52-L59 — type InterceptPageAction = | { type: "newRuleOpened" } | { type: "editRuleOpened"; rule: InterceptRule } | { type: "editorChanged"; patch: Partial<Pick<RuleEditor, "open" | "regexWarn">> } | { type: "formFieldChanged"; patch: Partial<RuleForm> } | { type: "scopeOpenChanged"; open: boolean } | { type: "scopeLoaded"; enabledTools: string[] } | { type: "scopeToolChecked"; key: string; checked: boolean };
- formFromRule · function · L66-L80 — function formFromRule(rule: InterceptRule): RuleForm
- interceptPageReducer · function · L82-L109 — function interceptPageReducer(state: InterceptPageState, action: InterceptPageAction): InterceptPageState
