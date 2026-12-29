# traffic/ca_race_test.go

- treeEntry · struct · L19-L24 — treeEntry
- treeSnapshot · function · L27-L55 — func treeSnapshot(t *testing.T, root string) map[string]treeEntry
- treeDiff · function · L58-L80 — func treeDiff(before, after map[string]treeEntry) string
- caRaceAttack · struct · L84-L87 — caRaceAttack
- caRaceRun · struct · L108-L114 — caRaceRun
- runCARace · function · L118-L159 — func runCARace(t *testing.T, a caRaceAttack, delay time.Duration) caRaceRun
- TestOpenCalibratedCARace · function · L167-L203 — func TestOpenCalibratedCARace(t *testing.T)
