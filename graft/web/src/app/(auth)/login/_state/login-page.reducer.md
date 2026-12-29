# web/src/app/(auth)/login/_state/login-page.reducer.ts

- LoginForm · type · L3-L6 — type LoginForm = { password: string; agreed: boolean; };
- LoginTerms · type · L8-L11 — type LoginTerms = { open: boolean; readToEnd: boolean; };
- LoginStatus · type · L13-L17 — type LoginStatus = { checking: boolean; submitting: boolean; error: string; };
- LoginPageState · type · L19-L23 — type LoginPageState = { form: LoginForm; terms: LoginTerms; status: LoginStatus; };
- LoginPageAction · type · L25-L34 — type LoginPageAction = | { type: "formChanged"; patch: Partial<LoginForm> } | { type: "termsChanged"; patch: Partial<LoginTerms> } | { type: "termsAgreed" } | { type: "statusCheckFailed"; error: string } | { type: "statusChecked" } | { type: "validationFailed"; error: string } | { type: "submitStarted" } | { type: "submitFailed"; error: string } | { type: "submitFinished" };
- withStatus · function · L42-L44 — function withStatus(state: LoginPageState, patch: Partial<LoginStatus>): LoginPageState
- loginPageReducer · function · L46-L65 — function loginPageReducer(state: LoginPageState, action: LoginPageAction): LoginPageState
