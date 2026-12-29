# traffic/capture_test.go

- fakeDirectLeg · struct · L31-L36 — fakeDirectLeg
- startDirectLeg · function · L38-L49 — func startDirectLeg(t *testing.T, routes map[string]string) *fakeDirectLeg
- port · method · L51-L53 — func (d *fakeDirectLeg) port() int
- targets · method · L55-L59 — func (d *fakeDirectLeg) targets() []string
- ServeHTTP · method · L61-L84 — func (d *fakeDirectLeg) ServeHTTP(w http.ResponseWriter, r *http.Request)
- markerURL · function · L88-L92 — func markerURL(tr *Traffic, proxyURL string, port int) string
- TestCaptureMarkerMatchesSandbox · function · L94-L101 — func TestCaptureMarkerMatchesSandbox(t *testing.T)
- TestCaptureDirectLeg · function · L103-L142 — func TestCaptureDirectLeg(t *testing.T)
- TestCaptureChainedConnectionUsesDirectLeg · function · L148-L213 — func TestCaptureChainedConnectionUsesDirectLeg(t *testing.T)
- TestCaptureMarkerNotForwarded · function · L216-L245 — func TestCaptureMarkerNotForwarded(t *testing.T)
- TestRecordViewsStampsTaskID · function · L248-L263 — func TestRecordViewsStampsTaskID(t *testing.T)
- TestCaptureMarkerAttributesTask · function · L267-L296 — func TestCaptureMarkerAttributesTask(t *testing.T)
- TestTaskIDSurvivesConnClose · function · L300-L313 — func TestTaskIDSurvivesConnClose(t *testing.T)
- TestFlowDurationExcludesPacingWait · function · L318-L352 — func TestFlowDurationExcludesPacingWait(t *testing.T)
- TestFlowTasksReleasedWithoutRecording · function · L357-L423 — func TestFlowTasksReleasedWithoutRecording(t *testing.T)
- TestAdmitRejectsUnauthenticatedClients · function · L425-L708 — func TestAdmitRejectsUnauthenticatedClients(t *testing.T)
