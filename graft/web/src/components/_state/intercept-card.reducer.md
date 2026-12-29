# web/src/components/_state/intercept-card.reducer.ts

- InterceptDecision · type · L11-L11 — type InterceptDecision = "allowed" | "denied" | "timeout";
- InterceptCardRequest · type · L13-L13 — type InterceptCardRequest = "decide";
- InterceptApproval · type · L15-L21 — type InterceptApproval = { pending: InterceptPending | null; decided: InterceptDecision | null; statusError: string; /** Bumped by "Retry details" to reload the approval. */ retry: number; };
- InterceptCardState · type · L23-L29 — type InterceptCardState = { detail: Record<string, unknown> | null; approval: InterceptApproval; expanded: boolean; /** Decision errors are toasted; only `pending` is used. */ requests: Requests<InterceptCardRequest>; };
- InterceptCardAction · type · L31-L38 — type InterceptCardAction = | RequestAction<InterceptCardRequest> | { type: "detailLoaded"; detail: Record<string, unknown> } | { type: "approvalLoaded"; pending: InterceptPending } | { type: "approvalLoadFailed"; error: string } | { type: "retryRequested" } | { type: "decided"; decision: InterceptDecision } | { type: "expandedChanged"; expanded: boolean };
- interceptCardReducer · function · L47-L70 — function interceptCardReducer(state: InterceptCardState, action: InterceptCardAction): InterceptCardState
