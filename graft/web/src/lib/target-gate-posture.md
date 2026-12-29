# web/src/lib/target-gate-posture.ts

- requestWithDeadline · function · L4-L24 — function requestWithDeadline<T>(load: (signal: AbortSignal) => Promise<T>, timeoutMs: number)
- rejectDeadline · function · L6-L6 — rejectDeadline: (error: Error) => void = ()
- createPostureRefresher · function · L26-L70 — function createPostureRefresher<T>( load: (signal: AbortSignal) => Promise<T>, onResult: (value: T) => void, onUnavailable: () => void, timeoutMs = 5_000, )
- refresh · function · L37-L61 — refresh = (): Promise<void>
- TargetGatePostureCounts · type · L72-L72 — type TargetGatePostureCounts = { ungated: number; optedOut: number; turbo: number };
- readPostureCounts · function · L77-L97 — function readPostureCounts(result: { ungated_unfinished_tasks: number; explicit_opt_out_tasks: number; turbo_unfinished_tasks?: number; }): TargetGatePostureCounts | null
