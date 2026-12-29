# server/isolation_root_linux_test.go

- isolationRootFixture · struct · L18-L21 — isolationRootFixture
- newIsolationRootFixture · function · L23-L46 — func newIsolationRootFixture(t *testing.T) *isolationRootFixture
- targets · method · L48-L50 — func (f *isolationRootFixture) targets() IsolationTargets
- TestIsolationSelfTestPassesAsRoot · function · L56-L64 — func TestIsolationSelfTestPassesAsRoot(t *testing.T)
- TestIsolationSelfTestDetectsReadableSecretAsRoot · function · L68-L90 — func TestIsolationSelfTestDetectsReadableSecretAsRoot(t *testing.T)
- TestSecretOpenFailureOnFIFO · function · L92-L108 — func TestSecretOpenFailureOnFIFO(t *testing.T)
- TestIsolationSelfTestDetectsMissingShimAsRoot · function · L112-L118 — func TestIsolationSelfTestDetectsMissingShimAsRoot(t *testing.T)
- TestPrepareExecPrivilegeOwnsKeysAndConfigAsRoot · function · L123-L167 — func TestPrepareExecPrivilegeOwnsKeysAndConfigAsRoot(t *testing.T)
- TestIsolationSelfTestDetectsWritableDirsAsRoot · function · L171-L193 — func TestIsolationSelfTestDetectsWritableDirsAsRoot(t *testing.T)
- TestIsolationSelfTestDetectsReplaceableParentAsRoot · function · L197-L216 — func TestIsolationSelfTestDetectsReplaceableParentAsRoot(t *testing.T)
- TestIsolationSelfTestDetectsWritableSkillsAsRoot · function · L221-L259 — func TestIsolationSelfTestDetectsWritableSkillsAsRoot(t *testing.T)
- TestIsolationSelfTestDetectsPasswordlessDatabaseAsRoot · function · L263-L272 — func TestIsolationSelfTestDetectsPasswordlessDatabaseAsRoot(t *testing.T)
