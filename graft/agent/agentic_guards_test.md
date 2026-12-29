# agent/agentic_guards_test.go

- ensureTestSecrets · function · L23-L36 — func ensureTestSecrets(t *testing.T, d *db.DB)
- guardTaskStore · function · L40-L50 — func guardTaskStore(t *testing.T) *db.ExplorationStore
- callGuardTool · function · L52-L59 — func callGuardTool(t *testing.T, tool actool.CoreTool, input string) actool.Result
- addGuardNode · function · L61-L68 — func addGuardNode(t *testing.T, s *db.ExplorationStore, kind string, payload map[string]any, state string) int64
- nodeState · function · L70-L77 — func nodeState(t *testing.T, s *db.ExplorationStore, id int64) string
- TestGoalMetRefusesWhileGoalsOpen · function · L81-L102 — func TestGoalMetRefusesWhileGoalsOpen(t *testing.T)
- TestGoalMetWithoutGoalNodes · function · L105-L111 — func TestGoalMetWithoutGoalNodes(t *testing.T)
- seedTestTrafficSnapshot · function · L113-L124 — func seedTestTrafficSnapshot(trafficID, rawURL, reqHash, respHash string) db.TrafficEvidenceSnapshot
- seedFindingAsset · function · L128-L136 — func seedFindingAsset(t *testing.T, d *db.DB, task *db.Task, rawURL string) int64
- seedProvenFinding · function · L138-L168 — func seedProvenFinding(t *testing.T, d *db.DB, task *db.Task, trafficID, rawURL string, assetIDs []int64) *db.RecordedFinding
- TestProveGoalRequiresObservedFact · function · L174-L231 — func TestProveGoalRequiresObservedFact(t *testing.T)
- TestAddHintRecordsOrigin · function · L236-L260 — func TestAddHintRecordsOrigin(t *testing.T)
- TestRenderTriggersHintOrigin · function · L265-L287 — func TestRenderTriggersHintOrigin(t *testing.T)
- TestGoalMetSucceedsWithWaivedGoal · function · L291-L301 — func TestGoalMetSucceedsWithWaivedGoal(t *testing.T)
- TestProveGoalRefusesWaivedGoal · function · L304-L317 — func TestProveGoalRefusesWaivedGoal(t *testing.T)
- TestProveGoalCompletesWithWaivedGoal · function · L322-L349 — func TestProveGoalCompletesWithWaivedGoal(t *testing.T)
