# agent/decoy_evidence_test.go

- decoyRecorder · struct · L18-L23 — decoyRecorder
- Record · method · L25-L27 — func (*decoyRecorder) Record(context.Context, db.RecordFindingInput, []db.TrafficRef) (*db.RecordedFinding, error)
- SuspectedDecoys · method · L29-L32 — func (r *decoyRecorder) SuspectedDecoys(_ context.Context, taskID int64, ids []string) (map[string]string, error)
- TestFindingOnDecoysOnly · function · L34-L66 — func TestFindingOnDecoysOnly(t *testing.T)
- TestDecoyGoalRefusal · function · L68-L88 — func TestDecoyGoalRefusal(t *testing.T)
- duplicateBinderStub · struct · L90-L93 — duplicateBinderStub
- BindForTask · method · L95-L97 — func (s *duplicateBinderStub) BindForTask(_ context.Context, _, findingID int64, _ []db.TrafficRef) (*db.FindingTraffic, error)
- TestBindDuplicateTrafficReportsUnchangedRole · function · L99-L115 — func TestBindDuplicateTrafficReportsUnchangedRole(t *testing.T)
- TestDecoyFindingDoesNotCloseGoalPG · function · L119-L289 — func TestDecoyFindingDoesNotCloseGoalPG(t *testing.T)
