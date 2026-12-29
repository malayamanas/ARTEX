# server/stagnation_intent_test.go

- stagnationFixture · struct · L15-L20 — stagnationFixture
- newStagnationFixture · function · L22-L28 — func newStagnationFixture(t *testing.T, m *Manager, task string) *stagnationFixture
- start · method · L30-L32 — func (f *stagnationFixture) start(intent int64)
- send · method · L35-L37 — func (f *stagnationFixture) send(intent int64, n int)
- sendTimed · method · L40-L50 — func (f *stagnationFixture) sendTimed(intent int64, durations ...int64)
- blocked · method · L53-L68 — func (f *stagnationFixture) blocked(intent int64, tool string) string
- expect · method · L70-L75 — func (f *stagnationFixture) expect(when string, intent int64, tool, want string)
- TestStagnationBlocksOnlyTheIntentThatLoops · function · L78-L93 — func TestStagnationBlocksOnlyTheIntentThatLoops(t *testing.T)
- TestStagnationBudgetStartsWithTheIntent · function · L96-L122 — func TestStagnationBudgetStartsWithTheIntent(t *testing.T)
- TestStagnationSparesATimeBasedExtraction · function · L126-L136 — func TestStagnationSparesATimeBasedExtraction(t *testing.T)
- TestStagnationForgetsAnEndedIntent · function · L139-L151 — func TestStagnationForgetsAnEndedIntent(t *testing.T)
- TestStagnationWithoutAnIntent · function · L155-L167 — func TestStagnationWithoutAnIntent(t *testing.T)
- TestStagnationWarningSparesFileTools · function · L170-L178 — func TestStagnationWarningSparesFileTools(t *testing.T)
- TestTargetHealthStillWarnsTheWholeTask · function · L181-L201 — func TestTargetHealthStillWarnsTheWholeTask(t *testing.T)
- TestStagnationOfAnIntentMarksTheFrontierPG · function · L204-L225 — func TestStagnationOfAnIntentMarksTheFrontierPG(t *testing.T)
- TestBashLoopSessionNamesTheIntent · function · L228-L242 — func TestBashLoopSessionNamesTheIntent(t *testing.T)
