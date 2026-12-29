# web/src/app/(main)/system/intercept/assets/_state/asset-intercept-page.reducer.ts

- RuleForm · type · L3-L8 — type RuleForm = { enabled: boolean; kind: AssetInterceptKind; pattern: string; note: string; };
- defaultForm · function · L10-L10 — defaultForm = (): RuleForm
- RuleEditor · type · L12-L17 — type RuleEditor = { open: boolean; /** Rule being edited; null = creating a new one. */ editing: AssetInterceptRule | null; form: RuleForm; };
- AssetInterceptPageState · type · L19-L21 — type AssetInterceptPageState = { editor: RuleEditor; };
- AssetInterceptPageAction · type · L23-L27 — type AssetInterceptPageAction = | { type: "newRuleOpened" } | { type: "editRuleOpened"; rule: AssetInterceptRule } | { type: "editorOpenChanged"; open: boolean } | { type: "formFieldChanged"; patch: Partial<RuleForm> };
- assetInterceptPageReducer · function · L33-L50 — function assetInterceptPageReducer( state: AssetInterceptPageState, action: AssetInterceptPageAction, ): AssetInterceptPageState
