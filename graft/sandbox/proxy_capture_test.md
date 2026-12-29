# sandbox/proxy_capture_test.go

- fakeRecorder · struct · L31-L37 — fakeRecorder
- log · method · L39-L44 — func (f *fakeRecorder) log(what, auth string)
- requests · method · L46-L50 — func (f *fakeRecorder) requests() ([]string, []string)
- ServeHTTP · method · L52-L97 — func (f *fakeRecorder) ServeHTTP(w http.ResponseWriter, r *http.Request)
- captureChain · function · L105-L140 — func captureChain(t *testing.T, pol *EgressPolicy) (*http.Client, *fakeRecorder, int)
- captureTestPolicy · function · L144-L163 — func captureTestPolicy(t *testing.T) (*EgressPolicy, string)
- auditEntries · function · L165-L183 — func auditEntries(t *testing.T, path string) []EgressLogEntry
- TestEgressProxyCaptureChainsAllowedTraffic · function · L189-L266 — func TestEgressProxyCaptureChainsAllowedTraffic(t *testing.T)
- TestEgressProxyCaptureStillDeniesOutOfScope · function · L273-L351 — func TestEgressProxyCaptureStillDeniesOutOfScope(t *testing.T)
- TestEgressProxyCaptureDirectLegEnforcesPolicy · function · L355-L379 — func TestEgressProxyCaptureDirectLegEnforcesPolicy(t *testing.T)
- TestEgressProxyCaptureUpstreamDownFailsClosed · function · L383-L432 — func TestEgressProxyCaptureUpstreamDownFailsClosed(t *testing.T)
- TestEgressProxyCapturePlainCloseAfterDialLogsCaptureError · function · L436-L481 — func TestEgressProxyCapturePlainCloseAfterDialLogsCaptureError(t *testing.T)
- TestCaptureMarkerPasswordTaskID · function · L483-L502 — func TestCaptureMarkerPasswordTaskID(t *testing.T)
- TestEgressProxyForwardsCallTokenAndStripsProxyAuth · function · L504-L588 — func TestEgressProxyForwardsCallTokenAndStripsProxyAuth(t *testing.T)
