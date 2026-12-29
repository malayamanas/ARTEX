# agent/bash_preempt.go

- BashLoopSession · struct · L19-L24 — BashLoopSession
- BashLoopHooks · struct · L30-L32 — BashLoopHooks
- bashLoopHooksKey · struct · L34-L34 — bashLoopHooksKey
- WithBashLoopHooks · function · L37-L42 — func WithBashLoopHooks(ctx context.Context, h BashLoopHooks) context.Context
- bashLoopHooksFrom · function · L44-L50 — func bashLoopHooksFrom(ctx context.Context) (BashLoopHooks, bool)
- bashSandboxExecMeta · struct · L52-L55 — bashSandboxExecMeta
- bashSandboxExecMetaKey · struct · L57-L57 — bashSandboxExecMetaKey
- withBashSandboxExecMeta · function · L59-L61 — func withBashSandboxExecMeta(ctx context.Context, meta bashSandboxExecMeta) context.Context
- bashSandboxExecMetaFrom · function · L63-L69 — func bashSandboxExecMetaFrom(ctx context.Context) bashSandboxExecMeta
- newBashExecID · function · L71-L77 — func newBashExecID() string
- rewriteBashProxyEnv · function · L79-L95 — func rewriteBashProxyEnv(env []string, rewrite func(string) string) []string
- isBashProxyEnvVar · function · L97-L104 — func isBashProxyEnvVar(name string) bool
- bashLoopTaskID · function · L106-L117 — func bashLoopTaskID(ctx context.Context) string
- appendBashLoopDigest · function · L119-L126 — func appendBashLoopDigest(res actool.Result, digest string) actool.Result
