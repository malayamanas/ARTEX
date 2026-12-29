# server/chunkupload_test.go

- initChunkSession · function · L25-L38 — func initChunkSession(t *testing.T, s *Server, payload map[string]any) (int, map[string]any)
- putChunkPart · function · L40-L47 — func putChunkPart(s *Server, uploadID string, index int, data []byte) *httptest.ResponseRecorder
- completeChunkSession · function · L49-L58 — func completeChunkSession(t *testing.T, s *Server, uploadID string) (int, map[string]any)
- TestChunkUploadConcurrentOutOfOrderAndRetry · function · L60-L143 — func TestChunkUploadConcurrentOutOfOrderAndRetry(t *testing.T)
- TestChunkUploadServerConcurrencyBound · function · L145-L230 — func TestChunkUploadServerConcurrencyBound(t *testing.T)
- TestChunkUploadCancelFailureAndTimeoutCleanup · function · L232-L319 — func TestChunkUploadCancelFailureAndTimeoutCleanup(t *testing.T)
- TestChunkUploadSecurityAndHardening · function · L321-L367 — func TestChunkUploadSecurityAndHardening(t *testing.T)
- runChunkThroughputBench · function · L371-L455 — func runChunkThroughputBench(t testing.TB, totalBytes, chunkSize, concurrency int, rtt time.Duration, streamBytesPerSec int64) time.Duration
- TestChunkUploadConcurrency1vs4Benchmark · function · L457-L471 — func TestChunkUploadConcurrency1vs4Benchmark(t *testing.T)
- TestChunkUploadStartupOrphanReapAndContextCancel · function · L473-L517 — func TestChunkUploadStartupOrphanReapAndContextCancel(t *testing.T)
- TestChunkUploadFinalizeParentSwapCannotReachDeniedSubtree · function · L519-L677 — func TestChunkUploadFinalizeParentSwapCannotReachDeniedSubtree(t *testing.T)
- TestChunkUploadWorkspaceAtomicReplacement · function · L679-L810 — func TestChunkUploadWorkspaceAtomicReplacement(t *testing.T)
