# server/native_http_receipt_test.go

- newNativeReceiptTestServer · function · L24-L48 — func newNativeReceiptTestServer(t *testing.T) *Server
- nativeReceiptTestContext · function · L50-L53 — func nativeReceiptTestContext(id string, emit func(db.Activity)) context.Context
- TestNativeHTTPReceiptRealSends · function · L55-L137 — func TestNativeHTTPReceiptRealSends(t *testing.T)
- TestNativeHTTPReceiptRequiredSandbox · function · L141-L172 — func TestNativeHTTPReceiptRequiredSandbox(t *testing.T)
- TestNativeHTTPReceiptRequiresTaskAndRecorder · function · L174-L206 — func TestNativeHTTPReceiptRequiresTaskAndRecorder(t *testing.T)
- TestNativeHTTPReceiptCacheAndRetry · function · L208-L237 — func TestNativeHTTPReceiptCacheAndRetry(t *testing.T)
- TestNativeHTTPReceiptAmbiguousResponses · function · L239-L295 — func TestNativeHTTPReceiptAmbiguousResponses(t *testing.T)
- TestNativeHTTPReceiptConcurrentTLS · function · L297-L364 — func TestNativeHTTPReceiptConcurrentTLS(t *testing.T)
- result · struct · L322-L325 — result
- nativeReceiptWaitContext · struct · L369-L372 — nativeReceiptWaitContext
- Done · method · L374-L377 — func (ctx nativeReceiptWaitContext) Done() <-chan struct{}
- TestNativeHTTPReceiptCoalescedFollower · function · L379-L445 — func TestNativeHTTPReceiptCoalescedFollower(t *testing.T)
