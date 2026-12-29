# sandbox/docker_cleanup_test.go

- fakeDocker · struct · L20-L40 — fakeDocker
- ServeHTTP · method · L42-L128 — func (f *fakeDocker) ServeHTTP(w http.ResponseWriter, r *http.Request)
- seen · method · L130-L139 — func (f *fakeDocker) seen(prefix string) bool
- newFakeDockerBackend · function · L141-L144 — func newFakeDockerBackend(t *testing.T, f http.Handler) *DockerBackend
- newFakeDockerBackendWithConfig · function · L146-L174 — func newFakeDockerBackendWithConfig(t *testing.T, cfg DockerConfig, f http.Handler) *DockerBackend
- seedTask · function · L176-L180 — func seedTask(b *DockerBackend, taskID, workerID, proxyID, netName string) *taskContainers
- TestKillKeepsStateWhenContainerRemovalFails · function · L185-L199 — func TestKillKeepsStateWhenContainerRemovalFails(t *testing.T)
- TestKillClearsWorkerOnlyWhenRemovalProven · function · L202-L216 — func TestKillClearsWorkerOnlyWhenRemovalProven(t *testing.T)
- TestKillTreatsAbsentWorkerAsStopped · function · L220-L231 — func TestKillTreatsAbsentWorkerAsStopped(t *testing.T)
- TestKillUsesFreshContextAfterCancellation · function · L235-L251 — func TestKillUsesFreshContextAfterCancellation(t *testing.T)
- TestDeleteKeepsStateWhenProxyRemovalFails · function · L256-L288 — func TestDeleteKeepsStateWhenProxyRemovalFails(t *testing.T)
- TestDeleteUnpublishesOnlyAfterFullSuccess · function · L291-L305 — func TestDeleteUnpublishesOnlyAfterFullSuccess(t *testing.T)
- TestDeleteRetainsWorkerAfterRemovalFailure · function · L307-L337 — func TestDeleteRetainsWorkerAfterRemovalFailure(t *testing.T)
- TestDeleteUsesFreshContextAfterCancellation · function · L341-L354 — func TestDeleteUsesFreshContextAfterCancellation(t *testing.T)
- TestDeleteTreatsAbsentResourcesAsSuccess · function · L358-L371 — func TestDeleteTreatsAbsentResourcesAsSuccess(t *testing.T)
