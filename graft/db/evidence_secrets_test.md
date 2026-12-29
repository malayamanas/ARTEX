# db/evidence_secrets_test.go

- evidenceFixture · function · L19-L55 — func evidenceFixture(t *testing.T, d *DB, tag string, legacy bool) (*Task, int64, TrafficEvidenceSnapshot)
- rawHeads · function · L58-L69 — func rawHeads(t *testing.T, d *DB, id string) (req, resp string)
- assertClearHeads · function · L73-L90 — func assertClearHeads(t *testing.T, d *DB, findingID int64, want TrafficEvidenceSnapshot)
- TestEvidenceHeadsSealedAtInsert · function · L92-L104 — func TestEvidenceHeadsSealedAtInsert(t *testing.T)
- TestEvidenceHeadsBackfillAndKeyChecks · function · L106-L167 — func TestEvidenceHeadsBackfillAndKeyChecks(t *testing.T)
- TestEvidenceHeadsArchiveRoundTrip · function · L171-L245 — func TestEvidenceHeadsArchiveRoundTrip(t *testing.T)
