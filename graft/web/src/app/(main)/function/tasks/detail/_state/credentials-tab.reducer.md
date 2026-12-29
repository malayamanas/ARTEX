# web/src/app/(main)/function/tasks/detail/_state/credentials-tab.reducer.ts

- CredentialForm · type · L12-L18 — type CredentialForm = { domain: string; username: string; /** Empty means the agent generates and records it. */ password: string; note: string; };
- CredentialsTabState · type · L20-L27 — type CredentialsTabState = { /** Null until the first load succeeds. */ items: TaskCredential[] | null; /** Last load/add/delete error; only the busy flag of `requests.add` is used. */ error: string; form: CredentialForm; requests: Requests<"add">; };
- CredentialsTabAction · type · L29-L34 — type CredentialsTabAction = | RequestAction<"add"> | { type: "listLoaded"; items: TaskCredential[] } | { type: "failed"; error: string } | { type: "formFieldChanged"; patch: Partial<CredentialForm> } | { type: "credentialAdded" };
- credentialsTabReducer · function · L45-L59 — function credentialsTabReducer(state: CredentialsTabState, action: CredentialsTabAction): CredentialsTabState
