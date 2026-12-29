# sandbox/docker_extra_binds_test.go

- newExtraBindsBackend · function · L19-L34 — func newExtraBindsBackend(t *testing.T, cfg DockerConfig, f http.Handler) *DockerBackend
- selfMountsHandlerFunc · function · L39-L47 — func selfMountsHandlerFunc(mounts []mountPair) http.HandlerFunc
- pathInSlice · function · L49-L56 — func pathInSlice(roots []string, p string) bool
- TestResolveHostKeysRootDerivesFromWorkspace · function · L58-L72 — func TestResolveHostKeysRootDerivesFromWorkspace(t *testing.T)
- TestResolveHostKeysRootExplicitOverride · function · L74-L86 — func TestResolveHostKeysRootExplicitOverride(t *testing.T)
- TestResolveHostKeysRootUnknown · function · L88-L99 — func TestResolveHostKeysRootUnknown(t *testing.T)
- TestResolveHostKeysRootLegacyMount · function · L101-L114 — func TestResolveHostKeysRootLegacyMount(t *testing.T)
- TestBuildExtraBindPolicyIdentityAndRefused · function · L116-L147 — func TestBuildExtraBindPolicyIdentityAndRefused(t *testing.T)
- TestBuildExtraBindPolicyRefusesSymlinkResolvedArtexDir · function · L149-L177 — func TestBuildExtraBindPolicyRefusesSymlinkResolvedArtexDir(t *testing.T)
- extraBindsTestDirs · function · L182-L198 — func extraBindsTestDirs(t *testing.T) (wsRoot, auditRoot, kbRoot, kb, realKB string)
- TestWorkerExtraBindsAppendsResolvedReadOnly · function · L200-L217 — func TestWorkerExtraBindsAppendsResolvedReadOnly(t *testing.T)
- TestWorkerExtraBindsDropsWritable · function · L219-L236 — func TestWorkerExtraBindsDropsWritable(t *testing.T)
- TestWorkerExtraBindsUnsetIsNil · function · L238-L252 — func TestWorkerExtraBindsUnsetIsNil(t *testing.T)
- ensureTaskBindsHandler · function · L259-L313 — func ensureTaskBindsHandler(mounts []mountPair, workerBinds *[]string) http.HandlerFunc
- TestEnsureTaskWorkerBindsDefault · function · L315-L332 — func TestEnsureTaskWorkerBindsDefault(t *testing.T)
- TestEnsureTaskAppendsExtraBinds · function · L334-L359 — func TestEnsureTaskAppendsExtraBinds(t *testing.T)
