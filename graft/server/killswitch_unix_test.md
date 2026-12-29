# server/killswitch_unix_test.go

- readRecordedPIDs · function · L27-L42 — func readRecordedPIDs(path string) []int
- pidAlive · function · L44-L56 — func pidAlive(pid int) bool
- waitForPIDs · function · L58-L70 — func waitForPIDs(t *testing.T, path string, wantCount int, timeout time.Duration) []int
- assertAllPIDsDeadWithin · function · L72-L98 — func assertAllPIDsDeadWithin(t *testing.T, pids []int, limit time.Duration) time.Duration
- TestKillSwitchDirectBashProcessTree · function · L103-L169 — func TestKillSwitchDirectBashProcessTree(t *testing.T)
- TestEnginePauseKillSwitchKillsProcessTrees · function · L174-L253 — func TestEnginePauseKillSwitchKillsProcessTrees(t *testing.T)
- TestEnginePauseKillSwitchKillsEscapedDaemonsAndStopsEgress · function · L259-L372 — func TestEnginePauseKillSwitchKillsEscapedDaemonsAndStopsEgress(t *testing.T)
- TestPipeIntoShellRuleOnSeededRules · function · L378-L465 — func TestPipeIntoShellRuleOnSeededRules(t *testing.T)
