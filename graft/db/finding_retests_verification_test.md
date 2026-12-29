# db/finding_retests_verification_test.go

- runRetest · function · L10-L29 — func runRetest(t *testing.T, d *DB, fid int64, verdict, summary, finish string) int64
- verificationOf · function · L31-L38 — func verificationOf(t *testing.T, d *DB, fid int64) (status string, poe int, note string)
- TestRetestReproducedDoesNotVerifyUnverifiedFinding · function · L40-L47 — func TestRetestReproducedDoesNotVerifyUnverifiedFinding(t *testing.T)
- TestRetestFixedDoesNotVerifyButKeepsFixedStatus · function · L49-L63 — func TestRetestFixedDoesNotVerifyButKeepsFixedStatus(t *testing.T)
- TestRetestInconclusiveDoesNotDowngradeVerified · function · L65-L75 — func TestRetestInconclusiveDoesNotDowngradeVerified(t *testing.T)
- TestRetestReproducedDoesNotTouchVerified · function · L77-L87 — func TestRetestReproducedDoesNotTouchVerified(t *testing.T)
- TestRetestFailedOrStoppedLeavesVerificationUnchanged · function · L89-L104 — func TestRetestFailedOrStoppedLeavesVerificationUnchanged(t *testing.T)
- TestRetestLeavesNotAssessedAndBlockedUnchanged · function · L106-L120 — func TestRetestLeavesNotAssessedAndBlockedUnchanged(t *testing.T)
