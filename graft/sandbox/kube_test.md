# sandbox/kube_test.go

- newTestKubeBackend · function · L17-L44 — func newTestKubeBackend(t *testing.T, f *fakeKubeAPI, srv *httptest.Server, mods ...func(*KubeConfig)) *KubernetesBackend
- execReq · function · L46-L52 — func execReq(argv ...string) ExecRequest
- TestKubeDeleteRemovesPoliciesOnlyAfterPodsAreGone · function · L54-L112 — func TestKubeDeleteRemovesPoliciesOnlyAfterPodsAreGone(t *testing.T)
- TestKubeApplyPolicyUpdatesWithResourceVersionOnlyOwnPolicy · function · L114-L150 — func TestKubeApplyPolicyUpdatesWithResourceVersionOnlyOwnPolicy(t *testing.T)
- TestKubeDeniedCIDRsExtendDefaults · function · L152-L173 — func TestKubeDeniedCIDRsExtendDefaults(t *testing.T)
- TestKubeCancelledExecKeepsTask · function · L175-L189 — func TestKubeCancelledExecKeepsTask(t *testing.T)
- TestKubeIPv6ScopeHasNoMappedExcept · function · L193-L209 — func TestKubeIPv6ScopeHasNoMappedExcept(t *testing.T)
- policyAdmits · function · L213-L227 — func policyAdmits(pol map[string]any, addr netip.Addr) bool
- TestKubeNAT64FormsOfDeniedRangesAreNeverReachable · function · L231-L347 — func TestKubeNAT64FormsOfDeniedRangesAreNeverReachable(t *testing.T)
- TestKubeWorkerPythonBytecodeEnvAndPycacheMounts · function · L349-L396 — func TestKubeWorkerPythonBytecodeEnvAndPycacheMounts(t *testing.T)
