# db/task_archives_test.go

- archiveJSONTestRows · struct · L13-L16 — archiveJSONTestRows
- Next · method · L18-L24 — func (r *archiveJSONTestRows) Next() bool
- Scan · method · L26-L36 — func (r *archiveJSONTestRows) Scan(dest ...any) error
- Err · method · L38-L38 — func (r *archiveJSONTestRows) Err() error
- TestQueryArchiveRowsStreamsJSON · function · L40-L72 — func TestQueryArchiveRowsStreamsJSON(t *testing.T)
- TestWriteArchiveRowsProducesJSONSequence · function · L74-L99 — func TestWriteArchiveRowsProducesJSONSequence(t *testing.T)
- TestTaskArchiveFormatCompatibility · function · L101-L121 — func TestTaskArchiveFormatCompatibility(t *testing.T)
- TestPathScopeLegacyArchive · function · L123-L152 — func TestPathScopeLegacyArchive(t *testing.T)
- TestTaskArchiveDatabaseRoundTrip · function · L154-L495 — func TestTaskArchiveDatabaseRoundTrip(t *testing.T)
- TestTaskArchiveBlockersIgnoreQueuedDependents · function · L497-L542 — func TestTaskArchiveBlockersIgnoreQueuedDependents(t *testing.T)
- assertPerTaskBlockers · function · L546-L560 — func assertPerTaskBlockers(t *testing.T, d *DB, global map[int64]int64, want map[int64]int64)
- TestRecoverInterruptedArchiveRequiresManualRetry · function · L562-L596 — func TestRecoverInterruptedArchiveRequiresManualRetry(t *testing.T)
- assertArchiveGlobalStats · function · L598-L650 — func assertArchiveGlobalStats(t *testing.T, d *DB, profileName, skillName, toolName, vulnclass string)
- TestFillArchiveDefaults · function · L654-L681 — func TestFillArchiveDefaults(t *testing.T)
- TestFailTaskArchiveJobKeepsCommittedState · function · L687-L723 — func TestFailTaskArchiveJobKeepsCommittedState(t *testing.T)
