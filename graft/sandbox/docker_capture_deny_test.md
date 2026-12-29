# sandbox/docker_capture_deny_test.go

- captureExecDocker · struct · L16-L18 — captureExecDocker
- ServeHTTP · method · L20-L32 — func (f *captureExecDocker) ServeHTTP(w http.ResponseWriter, r *http.Request)
- newCaptureExecBackend · function · L34-L53 — func newCaptureExecBackend(t *testing.T, f *captureExecDocker, upstream string) *DockerBackend
- TestDockerCaptureExecPreservesDenyRules · function · L59-L149 — func TestDockerCaptureExecPreservesDenyRules(t *testing.T)
