# web/src/app/(auth)/setup/_state/setup-page.reducer.ts

- SetupForm · type · L3-L7 — type SetupForm = { password: string; confirm: string; setupToken: string; };
- SetupStatus · type · L9-L18 — type SetupStatus = { checking: boolean; /** * The initialization state could not be fetched. Do not default to "not initialized": that would show the setup * form to an instance that already has a password, and following it would overwrite the original. */ unavailable: boolean; submitting: boolean; error: string; };
- SetupPageState · type · L20-L23 — type SetupPageState = { form: SetupForm; status: SetupStatus; };
- SetupPageAction · type · L25-L32 — type SetupPageAction = | { type: "formFieldChanged"; patch: Partial<SetupForm> } | { type: "statusCheckFailed"; error: string } | { type: "statusChecked" } | { type: "validationFailed"; error: string } | { type: "submitStarted" } | { type: "submitFailed"; error: string } | { type: "submitFinished" };
- withStatus · function · L39-L41 — function withStatus(state: SetupPageState, patch: Partial<SetupStatus>): SetupPageState
- setupPageReducer · function · L43-L59 — function setupPageReducer(state: SetupPageState, action: SetupPageAction): SetupPageState
