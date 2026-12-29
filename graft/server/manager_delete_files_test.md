# server/manager_delete_files_test.go

- TestSeedAssociatesTargetAssetWithTask · function · L16-L48 — func TestSeedAssociatesTargetAssetWithTask(t *testing.T)
- TestDeleteTaskFilesRemovesOnlyOwnedWorkspaceAndTranscripts · function · L50-L96 — func TestDeleteTaskFilesRemovesOnlyOwnedWorkspaceAndTranscripts(t *testing.T)
- TestDeleteTaskFilesReportsTranscriptOnlyDeletion · function · L98-L111 — func TestDeleteTaskFilesReportsTranscriptOnlyDeletion(t *testing.T)
- TestDeleteTaskFilesMissingTargetsIsIdempotent · function · L113-L121 — func TestDeleteTaskFilesMissingTargetsIsIdempotent(t *testing.T)
- TestDeleteTaskFilesRemovesSpillDir · function · L126-L173 — func TestDeleteTaskFilesRemovesSpillDir(t *testing.T)
- TestStageTaskFilesRollbackRestoresWorkspaceAndTranscripts · function · L175-L215 — func TestStageTaskFilesRollbackRestoresWorkspaceAndTranscripts(t *testing.T)
- TestStageTaskFilesRollbackReportsRestoreFailure · function · L217-L235 — func TestStageTaskFilesRollbackReportsRestoreFailure(t *testing.T)
- TestManagerDeleteTaskRestoresFilesAndTrafficWhenPostgresDeleteFails · function · L237-L310 — func TestManagerDeleteTaskRestoresFilesAndTrafficWhenPostgresDeleteFails(t *testing.T)
- createDeleteFixture · function · L312-L330 — func createDeleteFixture(t *testing.T, root, relative string, isDir bool)
- assertPathMissing · function · L332-L337 — func assertPathMissing(t *testing.T, path string)
- assertPathExists · function · L339-L344 — func assertPathExists(t *testing.T, path string)
