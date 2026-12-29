# server/task_archive_commit_reconciliation_test.go

- archiveMutationFault · struct · L19-L24 — archiveMutationFault
- ReadTaskArchiveOutcome · method · L26-L31 — func (f archiveMutationFault) ReadTaskArchiveOutcome(ctx context.Context, id int64) (*pgdb.TaskArchiveOutcome, error)
- CompleteTaskArchive · method · L33-L44 — func (f archiveMutationFault) CompleteTaskArchive(jobID int64, snapshot *pgdb.TaskArchiveSnapshot, path, checksum string, original, compressed int64) error
- RestoreTaskArchiveWithLLMRecords · method · L46-L58 — func (f archiveMutationFault) RestoreTaskArchiveWithLLMRecords(jobID int64, snapshot *pgdb.TaskArchiveSnapshot, remaining int64, r io.Reader) ([]string, error)
- DeleteTaskArchiveStub · method · L60-L71 — func (f archiveMutationFault) DeleteTaskArchiveStub(jobID int64) error
- TestTaskArchiveLostCommitReplyKeepsAuthoritativeData · function · L73-L126 — func TestTaskArchiveLostCommitReplyKeepsAuthoritativeData(t *testing.T)
- TestTaskArchiveRolledBackMutationRestoresFiles · function · L130-L154 — func TestTaskArchiveRolledBackMutationRestoresFiles(t *testing.T)
- TestTaskArchiveUnknownOutcomeDefersToStartupRecovery · function · L158-L201 — func TestTaskArchiveUnknownOutcomeDefersToStartupRecovery(t *testing.T)
