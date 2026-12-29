# web/src/app/(main)/system/llm/_state/llm-page.reducer.ts

- LLMProfileEditor · type · L7-L11 — type LLMProfileEditor = { open: boolean; /** null = create. */ profile: LLMProfile | null; };
- LLMPageState · type · L13-L16 — type LLMPageState = { poolOpen: boolean; editor: LLMProfileEditor; };
- LLMPageAction · type · L18-L21 — type LLMPageAction = | { type: "poolOpenChanged"; open: boolean } | { type: "editorOpened"; profile: LLMProfile | null } | { type: "editorOpenChanged"; open: boolean };
- llmPageReducer · function · L28-L38 — function llmPageReducer(state: LLMPageState, action: LLMPageAction): LLMPageState
