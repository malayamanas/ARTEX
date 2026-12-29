# agent/finding_hint_degrade_test.go

- capturingRecorder · struct · L14-L14 — capturingRecorder
- Record · method · L16-L23 — func (r *capturingRecorder) Record(_ context.Context, in db.RecordFindingInput, refs []db.TrafficRef) (*db.RecordedFinding, error)
- TestReportFindingZeroHintIDIsNotAnError · function · L28-L60 — func TestReportFindingZeroHintIDIsNotAnError(t *testing.T)
- TestReportFindingNonHintNodeDegradesToExplicitRefs · function · L65-L109 — func TestReportFindingNonHintNodeDegradesToExplicitRefs(t *testing.T)
- TestReportFindingAbsentOrZeroHintIDWithoutTrafficRefs · function · L114-L159 — func TestReportFindingAbsentOrZeroHintIDWithoutTrafficRefs(t *testing.T)
- TestReportFindingStaleOrNonHintIDWithoutTrafficRefsDegradesCleanly · function · L164-L221 — func TestReportFindingStaleOrNonHintIDWithoutTrafficRefsDegradesCleanly(t *testing.T)
