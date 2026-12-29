# agent/filetools_identity_root_linux_test.go

- fileIdentityFixture · struct · L26-L30 — fileIdentityFixture
- newFileIdentityFixture · function · L32-L81 — func newFileIdentityFixture(t *testing.T) *fileIdentityFixture
- call · method · L83-L91 — func (f *fileIdentityFixture) call(t *testing.T, tool string, in map[string]any) actool.Result
- TestFileToolsRunAsExecutorAsRoot · function · L98-L142 — func TestFileToolsRunAsExecutorAsRoot(t *testing.T)
- TestFileToolsReadSpillAsRoot · function · L146-L173 — func TestFileToolsReadSpillAsRoot(t *testing.T)
- cancelAfterGrepStart · struct · L177-L180 — cancelAfterGrepStart
- Err · method · L182-L186 — func (c cancelAfterGrepStart) Err() error
- TestFileToolGrepCancellationDuringDeniedReadAsRoot · function · L188-L198 — func TestFileToolGrepCancellationDuringDeniedReadAsRoot(t *testing.T)
- TestIngestOpenRunsAsExecutorAsRoot · function · L201-L221 — func TestIngestOpenRunsAsExecutorAsRoot(t *testing.T)
- TestFileToolIdentityDoesNotLeakAsRoot · function · L226-L249 — func TestFileToolIdentityDoesNotLeakAsRoot(t *testing.T)
