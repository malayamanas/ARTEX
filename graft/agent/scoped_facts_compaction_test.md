# agent/scoped_facts_compaction_test.go

- appendWireActivityForTest · function · L13-L16 — func appendWireActivityForTest(t *testing.T, ts *db.ExplorationStore, tool, input, result string, isError bool)
- appendWireActivityForNodeForTest · function · L18-L32 — func appendWireActivityForNodeForTest(t *testing.T, ts *db.ExplorationStore, nodeID int64, tool, input, result string, isError bool)
- activitySeqForTest · function · L34-L41 — func activitySeqForTest(t *testing.T, ts *db.ExplorationStore) int64
- TestVerifiedScopePrincipalHashingAndModes · function · L43-L101 — func TestVerifiedScopePrincipalHashingAndModes(t *testing.T)
- scopedDebriefRecorder · struct · L103-L106 — scopedDebriefRecorder
- TrafficScopeForTask · method · L108-L111 — func (s *scopedDebriefRecorder) TrafficScopeForTask(_ context.Context, _ int64, id string) (VerifiedScope, bool, error)
- TestVerifiedScopeFactMatchingAndDebriefLookupWithoutSecrets · function · L113-L144 — func TestVerifiedScopeFactMatchingAndDebriefLookupWithoutSecrets(t *testing.T)
- TestRecordFactNegativeAttachesVerifiedScopeWithoutSecrets · function · L146-L211 — func TestRecordFactNegativeAttachesVerifiedScopeWithoutSecrets(t *testing.T)
- TestDebriefFalsifiedClaimGetsVerifiedScopeFromSession · function · L213-L242 — func TestDebriefFalsifiedClaimGetsVerifiedScopeFromSession(t *testing.T)
- TestPlannerCompactionThresholdAndInvariants · function · L244-L355 — func TestPlannerCompactionThresholdAndInvariants(t *testing.T)
- TestPlannerCompactionPayloadStaysInsideDataEnvelope · function · L357-L409 — func TestPlannerCompactionPayloadStaysInsideDataEnvelope(t *testing.T)
- TestPositiveBypassNotTaggedNegativeAndSecretHostsPathsRedacted · function · L411-L528 — func TestPositiveBypassNotTaggedNegativeAndSecretHostsPathsRedacted(t *testing.T)
