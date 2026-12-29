# sandbox/docker_mcp_deny_helper_test.go

- denyDocker · struct · L15-L18 — denyDocker
- ServeHTTP · method · L20-L56 — func (f *denyDocker) ServeHTTP(w http.ResponseWriter, r *http.Request)
- denyEnvs · method · L59-L73 — func (f *denyDocker) denyEnvs() []string
- newDenyBackend · function · L75-L83 — func newDenyBackend(t *testing.T, f *denyDocker) *DockerBackend
