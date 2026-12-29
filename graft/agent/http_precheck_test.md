# agent/http_precheck_test.go

- precheckInput · function · L31-L38 — func precheckInput(t testing.TB, v any) []byte
- wantProblem · function · L42-L53 — func wantProblem(t *testing.T, what, problem, field, cause string)
- TestHTTPPrecheckURL · function · L55-L121 — func TestHTTPPrecheckURL(t *testing.T)
- TestHTTPPrecheckPathAndQuery · function · L123-L209 — func TestHTTPPrecheckPathAndQuery(t *testing.T)
- TestHTTPPrecheckCredentials · function · L211-L266 — func TestHTTPPrecheckCredentials(t *testing.T)
- TestHTTPPrecheckJudgesOnlyWhatIsSent · function · L268-L332 — func TestHTTPPrecheckJudgesOnlyWhatIsSent(t *testing.T)
- TestHTTPPrecheckRefusalHoldsNoValue · function · L336-L355 — func TestHTTPPrecheckRefusalHoldsNoValue(t *testing.T)
- urlTool · function · L358-L366 — func urlTool(name string, ran *[]string, mu *sync.Mutex) actool.CoreTool
- TestHTTPPrecheckRunsBeforeTheOtherHooks · function · L370-L404 — func TestHTTPPrecheckRunsBeforeTheOtherHooks(t *testing.T)
- passingHooks · struct · L407-L407 — passingHooks
- PreToolUse · method · L409-L412 — func (h passingHooks) PreToolUse(context.Context, string, []byte) (bool, string, []byte)
- TestHTTPPrecheckWithoutInnerHooks · function · L414-L426 — func TestHTTPPrecheckWithoutInnerHooks(t *testing.T)
- TestHTTPPrecheckAgreesWithTheTools · function · L430-L455 — func TestHTTPPrecheckAgreesWithTheTools(t *testing.T)
- precheckLargeInputs · function · L457-L469 — func precheckLargeInputs(t testing.TB) map[string][]byte
- TestHTTPPrecheckIsBounded · function · L471-L480 — func TestHTTPPrecheckIsBounded(t *testing.T)
- BenchmarkHTTPPrecheck · function · L482-L497 — func BenchmarkHTTPPrecheck(b *testing.B)
