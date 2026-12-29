# agent/spill.go

- SetSpillDirMaker · function · L33-L35 — func SetSpillDirMaker(mkdir func(base, dir string) error, share func(dir string) error)
- TaskSpillDir · function · L39-L41 — func TaskSpillDir(base, taskID string) string
- SessionSpillDir · function · L45-L47 — func SessionSpillDir(base, sessionID string) string
- toolOutputDir · function · L53-L62 — func toolOutputDir(base, runDir, spillDir string) string
- TaskToolOutputDir · function · L65-L67 — func TaskToolOutputDir(base string, taskID int64, runDir string) string
- SessionToolOutputDir · function · L70-L72 — func SessionToolOutputDir(base, sessionID, runDir string) string
- spillDirCall · function · L79-L111 — func spillDirCall(ctx context.Context, base, tool string, in json.RawMessage) (string, bool)
- spillHooks · struct · L118-L122 — spillHooks
- SpillHooks · function · L126-L131 — func SpillHooks(hooks harness.HookRunner, dir string) harness.HookRunner
- PreToolUse · method · L133-L138 — func (h spillHooks) PreToolUse(ctx context.Context, name string, input []byte) (bool, string, []byte)
- PostToolUse · method · L140-L149 — func (h spillHooks) PostToolUse(ctx context.Context, name string, input, result []byte, isErr bool)
- Stop · method · L151-L156 — func (h spillHooks) Stop(ctx context.Context, messages []llm.Message) (bool, []string, string)
