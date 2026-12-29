# db/task_path_scope_test.go

- allowPathReview · function · L14-L14 — func allowPathReview(*sql.Tx) (bool, error)
- TestTaskPathScopeRejectsNULBeforeTransaction · function · L16-L30 — func TestTaskPathScopeRejectsNULBeforeTransaction(t *testing.T)
- TestTaskPathScopeReviewCleansModelText · function · L32-L60 — func TestTaskPathScopeReviewCleansModelText(t *testing.T)
- TestTaskPathScopeNotes · function · L62-L115 — func TestTaskPathScopeNotes(t *testing.T)
- TestTaskPathScopeAutomaticReview · function · L117-L198 — func TestTaskPathScopeAutomaticReview(t *testing.T)
- TestTaskPathScopeReviewConcurrentClaimAndSettle · function · L200-L254 — func TestTaskPathScopeReviewConcurrentClaimAndSettle(t *testing.T)
- claimedResult · struct · L210-L215 — claimedResult
- TestTaskPathScopeReviewCannotOverwriteHumanDecision · function · L256-L292 — func TestTaskPathScopeReviewCannotOverwriteHumanDecision(t *testing.T)
- TestTaskPathScopeGrantLimit · function · L294-L366 — func TestTaskPathScopeGrantLimit(t *testing.T)
- TestTaskPathScopeExpiredClaimCannotApprove · function · L368-L394 — func TestTaskPathScopeExpiredClaimCannotApprove(t *testing.T)
- TestTaskPathScopeSettlementChecksCurrentConfig · function · L396-L418 — func TestTaskPathScopeSettlementChecksCurrentConfig(t *testing.T)
- TestTaskPathScopePinCapacity · function · L420-L453 — func TestTaskPathScopePinCapacity(t *testing.T)
