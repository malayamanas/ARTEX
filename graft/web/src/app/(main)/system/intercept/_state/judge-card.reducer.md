# web/src/app/(main)/system/intercept/_state/judge-card.reducer.ts

- defaultJudge · function · L3-L12 — defaultJudge = (): JudgeConfig
- JudgeCardState · type · L14-L16 — type JudgeCardState = { cfg: JudgeConfig; };
- JudgeCardAction · type · L18-L20 — type JudgeCardAction = | { type: "configLoaded"; cfg: JudgeConfig } | { type: "configChanged"; patch: Partial<JudgeConfig> };
- judgeCardReducer · function · L26-L33 — function judgeCardReducer(state: JudgeCardState, action: JudgeCardAction): JudgeCardState
