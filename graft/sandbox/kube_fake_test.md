# sandbox/kube_fake_test.go

- fakeKubeAPI · struct · L21-L48 — fakeKubeAPI
- newFakeKubeAPI · function · L50-L66 — func newFakeKubeAPI(t *testing.T) (*fakeKubeAPI, *httptest.Server)
- serve · method · L70-L203 — func (f *fakeKubeAPI) serve(w http.ResponseWriter, r *http.Request)
- finalize · method · L206-L228 — func (f *fakeKubeAPI) finalize(kind, name string, o map[string]any)
- setPodPhase · method · L230-L236 — func (f *fakeKubeAPI) setPodPhase(name, phase string, ready bool)
- serveExec · method · L238-L305 — func (f *fakeKubeAPI) serveExec(w http.ResponseWriter, r *http.Request, pod string)
- matchSelector · function · L309-L321 — func matchSelector(o map[string]any, sel string) bool
- writeJSON · function · L323-L326 — func writeJSON(w http.ResponseWriter, v any)
- obj · method · L328-L332 — func (f *fakeKubeAPI) obj(kind, name string) map[string]any
- count · method · L334-L338 — func (f *fakeKubeAPI) count(kind string) int
- opsSnapshot · method · L340-L344 — func (f *fakeKubeAPI) opsSnapshot() []string
- lastExec · method · L346-L353 — func (f *fakeKubeAPI) lastExec() []string
- dig · function · L356-L374 — func dig(v any, path ...any) any
- envOf · function · L376-L382 — func envOf(container any) map[string]string
