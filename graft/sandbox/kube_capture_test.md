# sandbox/kube_capture_test.go

- TestKubeCaptureConfigValidation · function · L13-L72 — func TestKubeCaptureConfigValidation(t *testing.T)
- kubePodEnvMap · function · L74-L83 — func kubePodEnvMap(pod map[string]any) map[string]string
- kubePodPorts · function · L85-L94 — func kubePodPorts(pod map[string]any) []int
- kubePolicyHasPeerPort · function · L96-L127 — func kubePolicyHasPeerPort(pol map[string]any, dir, field string, wantLabels map[string]string, wantPort int) bool
- TestKubeCaptureChainsProxyMountsCAAndSetsNetworkPolicy · function · L129-L219 — func TestKubeCaptureChainsProxyMountsCAAndSetsNetworkPolicy(t *testing.T)
- TestKubeCaptureToggleOffUnchainsProxyAndPolicy · function · L221-L273 — func TestKubeCaptureToggleOffUnchainsProxyAndPolicy(t *testing.T)
- TestKubeCaptureTokenRotationRecreatesProxy · function · L275-L304 — func TestKubeCaptureTokenRotationRecreatesProxy(t *testing.T)
- TestKubeCaptureWithoutUpstreamUnchanged · function · L306-L359 — func TestKubeCaptureWithoutUpstreamUnchanged(t *testing.T)
- TestKubeCaptureReplacesRecoveredWorkerWithoutMount · function · L361-L393 — func TestKubeCaptureReplacesRecoveredWorkerWithoutMount(t *testing.T)
- TestKubeCaptureDeleteCleansUpCADir · function · L395-L418 — func TestKubeCaptureDeleteCleansUpCADir(t *testing.T)
