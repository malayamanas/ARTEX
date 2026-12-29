# server/task_archive_interrupt_test.go

- TestRemoteArchiveInterruptionRecovery · function · L22-L231 — func TestRemoteArchiveInterruptionRecovery(t *testing.T)
- recoveryObjects · struct · L233-L236 — recoveryObjects
- put · method · L238-L243 — func (o *recoveryObjects) put(uri string, data []byte)
- has · method · L244-L252 — func (o *recoveryObjects) has(uri string) bool
- newRecoveryObjectStore · function · L253-L302 — func newRecoveryObjectStore(t *testing.T) (*archivestore.Store, *recoveryObjects)
- TestArchivePartialRecoveryRetainsJournalOnFailure · function · L306-L403 — func TestArchivePartialRecoveryRetainsJournalOnFailure(t *testing.T)
