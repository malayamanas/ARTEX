# agent/duplicate_better_test.go

- improvingRecorder · struct · L16-L24 — improvingRecorder
- BindBetterForTask · method · L26-L42 — func (r *improvingRecorder) BindBetterForTask(_ context.Context, taskID, findingID int64, refs []db.TrafficRef, evidence string) (*db.FindingTraffic, []string, error)
- TestImproveDuplicate · function · L44-L89 — func TestImproveDuplicate(t *testing.T)
- TestBindDuplicateTrafficReusesCommittedImprovementBinding · function · L94-L129 — func TestBindDuplicateTrafficReusesCommittedImprovementBinding(t *testing.T)
- TestDuplicateReportsAreComparedWithTheFinding · function · L134-L173 — func TestDuplicateReportsAreComparedWithTheFinding(t *testing.T)
- TestFindingRunsInBrowser · function · L175-L197 — func TestFindingRunsInBrowser(t *testing.T)
- TestRetestTrafficAttributionInNonSandboxMode · function · L199-L243 — func TestRetestTrafficAttributionInNonSandboxMode(t *testing.T)
