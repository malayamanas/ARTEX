# agent/planner_role.go

- plannerNeverUses · function · L27-L29 — func plannerNeverUses(tool string) bool
- plannerRoleHooks · struct · L35-L43 — plannerRoleHooks
- newPlannerRoleHooks · function · L45-L47 — func newPlannerRoleHooks(inner harness.HookRunner, started func(context.Context) (bool, error)) *plannerRoleHooks
- PreToolUse · method · L49-L57 — func (h *plannerRoleHooks) PreToolUse(ctx context.Context, name string, input []byte) (bool, string, []byte)
- refusal · method · L60-L85 — func (h *plannerRoleHooks) refusal(ctx context.Context, name string, input []byte) string
- workersRan · method · L89-L99 — func (h *plannerRoleHooks) workersRan(ctx context.Context) bool
- PostToolUse · method · L101-L105 — func (h *plannerRoleHooks) PostToolUse(ctx context.Context, name string, input, result []byte, isErr bool)
- Stop · method · L107-L112 — func (h *plannerRoleHooks) Stop(ctx context.Context, messages []llm.Message) (bool, []string, string)
