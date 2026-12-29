# agent/planner_role_test.go

- roleInnerHooks · struct · L18-L25 — roleInnerHooks
- PreToolUse · method · L27-L35 — func (h *roleInnerHooks) PreToolUse(_ context.Context, name string, _ []byte) (bool, string, []byte)
- PostToolUse · method · L37-L37 — func (h *roleInnerHooks) PostToolUse(context.Context, string, []byte, []byte, bool)
- Stop · method · L39-L44 — func (h *roleInnerHooks) Stop(context.Context, []llm.Message) (bool, []string, string)
- workersRan · function · L46-L48 — func workersRan(v bool) func(context.Context) (bool, error)
- refusedForRole · function · L50-L62 — func refusedForRole(t *testing.T, h interface { PreToolUse(context.Context, string, []byte) (bool, string, []byte) }, tool, input string) bool
- TestPlannerRoleColdStartAllowsThreeProbes · function · L64-L83 — func TestPlannerRoleColdStartAllowsThreeProbes(t *testing.T)
- TestPlannerRoleParallelProbesShareTheLimit · function · L85-L105 — func TestPlannerRoleParallelProbesShareTheLimit(t *testing.T)
- TestPlannerRoleLocksProbesOnceWorkersRan · function · L107-L130 — func TestPlannerRoleLocksProbesOnceWorkersRan(t *testing.T)
- TestPlannerRoleStoreErrorKeepsTheLimit · function · L132-L142 — func TestPlannerRoleStoreErrorKeepsTheLimit(t *testing.T)
- TestPlannerRoleFiles · function · L144-L166 — func TestPlannerRoleFiles(t *testing.T)
- TestPlannerRoleNeverRefusesPlanning · function · L169-L191 — func TestPlannerRoleNeverRefusesPlanning(t *testing.T)
- TestPlannerRoleComposesWithOtherHooks · function · L193-L219 — func TestPlannerRoleComposesWithOtherHooks(t *testing.T)
- plannerRoleRun · function · L223-L250 — func plannerRoleRun(t *testing.T, p *Planner, provider *progressProbeProvider, s *db.ExplorationStore, id int64, script ...llm.Message) (inner []string, refused int, tools []string)
- TestPlannerRoleInPlanningRounds · function · L254-L298 — func TestPlannerRoleInPlanningRounds(t *testing.T)
