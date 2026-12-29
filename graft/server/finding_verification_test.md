# server/finding_verification_test.go

- TestNormalizeEvidenceText · function · L21-L32 — func TestNormalizeEvidenceText(t *testing.T)
- TestShortQuoteCapsAtSixtyRunes · function · L34-L39 — func TestShortQuoteCapsAtSixtyRunes(t *testing.T)
- verificationFixture · function · L43-L55 — func verificationFixture(t *testing.T, role string) (*Server, *db.RecordedFinding, func(string, string, string) *httptest.ResponseRecorder)
- updateReport · function · L59-L68 — func updateReport(t *testing.T, s *Server, nodeID int64, extra string) (string, bool)
- findingTaskContext · function · L72-L84 — func findingTaskContext(t *testing.T, s *Server, nodeID int64) context.Context
- storedVerification · function · L86-L93 — func storedVerification(t *testing.T, s *Server, findingID int64) (status string, poe int, note, report string)
- TestVerificationNoBindingPOE4Unverified · function · L95-L105 — func TestVerificationNoBindingPOE4Unverified(t *testing.T)
- TestVerificationProofPOE3MissingQuoteUnverified · function · L107-L117 — func TestVerificationProofPOE3MissingQuoteUnverified(t *testing.T)
- TestVerificationProofPOE3ExactQuoteVerified · function · L119-L130 — func TestVerificationProofPOE3ExactQuoteVerified(t *testing.T)
- TestVerificationShortQuoteUnverified · function · L132-L143 — func TestVerificationShortQuoteUnverified(t *testing.T)
- TestVerificationOldStyleCallUnverifiedWithoutError · function · L145-L155 — func TestVerificationOldStyleCallUnverifiedWithoutError(t *testing.T)
- TestVerificationUnreadableStoreNotAssessedReportSaved · function · L157-L171 — func TestVerificationUnreadableStoreNotAssessedReportSaved(t *testing.T)
- TestVerificationRejectsOutOfRangePOE · function · L173-L182 — func TestVerificationRejectsOutOfRangePOE(t *testing.T)
- TestVerificationColumnsExistWithHonestDefaults · function · L184-L198 — func TestVerificationColumnsExistWithHonestDefaults(t *testing.T)
- reportCall · function · L202-L210 — func reportCall(t *testing.T, s *Server, ctx context.Context, nodeID int64, report, extra string) (string, bool)
- TestUpdateFindingReportScopedToOwningTask · function · L217-L292 — func TestUpdateFindingReportScopedToOwningTask(t *testing.T)
- TestVerificationProofPOE3BrotliQuoteVerified · function · L294-L321 — func TestVerificationProofPOE3BrotliQuoteVerified(t *testing.T)
