# archivestore/s3_test.go

- TestS3RoundTripAndIntegrity · function · L22-L132 — func TestS3RoundTripAndIntegrity(t *testing.T)
- serveArchiveRange · function · L134-L152 — func serveArchiveRange(t *testing.T, w http.ResponseWriter, r *http.Request, data []byte)
- TestS3ReadbackRetriesInterruptedRange · function · L154-L193 — func TestS3ReadbackRetriesInterruptedRange(t *testing.T)
- testRangeStore · function · L195-L202 — func testRangeStore(t *testing.T, endpoint string) *Store
- TestS3ReadbackRejectsInvalidRangesAndExhaustedRetries · function · L204-L261 — func TestS3ReadbackRejectsInvalidRangesAndExhaustedRetries(t *testing.T)
- failedArchiveWriter · struct · L263-L263 — failedArchiveWriter
- Write · method · L265-L265 — func (w failedArchiveWriter) Write([]byte) (int, error)
- TestS3ReadbackPropagatesOutputFailure · function · L267-L285 — func TestS3ReadbackPropagatesOutputFailure(t *testing.T)
- TestS3ReadbackStopsOnCancellation · function · L287-L317 — func TestS3ReadbackStopsOnCancellation(t *testing.T)
- TestS3RejectsForeignLocations · function · L319-L333 — func TestS3RejectsForeignLocations(t *testing.T)
- TestS3UploadRejectsUnconfirmedEncryption · function · L335-L379 — func TestS3UploadRejectsUnconfirmedEncryption(t *testing.T)
- TestS3MultipartFailureAbortsUpload · function · L381-L420 — func TestS3MultipartFailureAbortsUpload(t *testing.T)
