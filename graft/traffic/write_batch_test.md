# traffic/write_batch_test.go

- whileLocked · function · L23-L42 — func whileLocked(t *testing.T, tr *Traffic, then func(), recorders ...func())
- recordPath · function · L45-L55 — func recordPath(t *testing.T, tr *Traffic, i int) func()
- TestWriteBatchSharesTransactions · function · L60-L96 — func TestWriteBatchSharesTransactions(t *testing.T)
- TestWriteBatchIsolatesFailures · function · L100-L164 — func TestWriteBatchIsolatesFailures(t *testing.T)
- TestWriteBatchOnClosedDatabase · function · L168-L187 — func TestWriteBatchOnClosedDatabase(t *testing.T)
- blobFiles · function · L189-L209 — func blobFiles(t *testing.T, dir string) (stored, staged []string)
- hashOf · function · L211-L214 — func hashOf(body []byte) string
- TestLargeBodyIsStagedOutsideTheLock · function · L218-L295 — func TestLargeBodyIsStagedOutsideTheLock(t *testing.T)
- TestBlobLeftoversOfACrash · function · L299-L324 — func TestBlobLeftoversOfACrash(t *testing.T)
- TestBlobWriteFailures · function · L329-L390 — func TestBlobWriteFailures(t *testing.T)
