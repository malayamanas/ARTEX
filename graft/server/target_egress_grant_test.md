# server/target_egress_grant_test.go

- TestTargetApprovalAllowEgressMatchesRunner · function · L15-L62 — func TestTargetApprovalAllowEgressMatchesRunner(t *testing.T)
- TestTargetApprovalWithoutFlagLeavesEgressEmpty · function · L64-L82 — func TestTargetApprovalWithoutFlagLeavesEgressEmpty(t *testing.T)
- TestTargetApprovalDenyDoesNotGrantEgress · function · L84-L103 — func TestTargetApprovalDenyDoesNotGrantEgress(t *testing.T)
- TestAllowEgressOnNonTargetWritesNothing · function · L105-L128 — func TestAllowEgressOnNonTargetWritesNothing(t *testing.T)
- TestBatchAllowEgressKeepsConversationApproval · function · L130-L168 — func TestBatchAllowEgressKeepsConversationApproval(t *testing.T)
- batchResult · function · L170-L188 — func batchResult(t *testing.T, body map[string]any, id int64) map[string]any
- stringList · function · L190-L205 — func stringList(t *testing.T, v any) []string
- TestEgressScopeFromTargetSkipsUnpinned · function · L207-L228 — func TestEgressScopeFromTargetSkipsUnpinned(t *testing.T)
