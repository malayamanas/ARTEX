# agent/filetools_identity_scope_root_linux_test.go

- ownFSIDs · function · L25-L30 — func ownFSIDs() (fsuid, fsgid int, groups []int)
- hasExecutorID · function · L35-L37 — func hasExecutorID(fsuid, fsgid int, groups []int) bool
- threadFSUID · function · L41-L52 — func threadFSUID(tid int) (int, error)
- threadsWithFSUID · function · L55-L72 — func threadsWithFSUID(t *testing.T, uid int) []int
- waitNoExecutorThread · function · L78-L96 — func waitNoExecutorThread(t *testing.T)
- waitThreadGone · function · L100-L117 — func waitThreadGone(t *testing.T, tid int)
- TestFileToolIdentityScopedToItsThreadAsRoot · function · L128-L230 — func TestFileToolIdentityScopedToItsThreadAsRoot(t *testing.T)
- TestFileToolIdentityPanicAsRoot · function · L236-L280 — func TestFileToolIdentityPanicAsRoot(t *testing.T)
- TestFileToolIdentityUnderLoadAndCancelAsRoot · function · L287-L363 — func TestFileToolIdentityUnderLoadAndCancelAsRoot(t *testing.T)
