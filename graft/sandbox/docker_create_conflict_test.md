# sandbox/docker_create_conflict_test.go

- fakeDockerConflict · struct · L17-L27 — fakeDockerConflict
- holderSpec · struct · L28-L33 — holderSpec
- labels · type · L34-L34 — labels map[string]string
- handler · method · L36-L72 — func (f *fakeDockerConflict) handler() http.Handler
- newConflictBackend · function · L74-L86 — func newConflictBackend(t *testing.T, fake *fakeDockerConflict) *DockerBackend
- conflictSpec · function · L88-L98 — func conflictSpec(taskID string) map[string]any
- TestCreateConflictReclaimsMatchingHolder · function · L105-L128 — func TestCreateConflictReclaimsMatchingHolder(t *testing.T)
- TestCreateConflictReclaimsOutdatedHolder · function · L130-L159 — func TestCreateConflictReclaimsOutdatedHolder(t *testing.T)
- TestCreateConflictReclaimsRemovedSpecKey · function · L164-L188 — func TestCreateConflictReclaimsRemovedSpecKey(t *testing.T)
- TestCreateConflictVanishedHolderNeverRemovesByName · function · L194-L207 — func TestCreateConflictVanishedHolderNeverRemovesByName(t *testing.T)
- TestCreateConflictRefusesSpecWithoutLabels · function · L213-L243 — func TestCreateConflictRefusesSpecWithoutLabels(t *testing.T)
- TestCreateConflictRefusesForeignHolder · function · L245-L261 — func TestCreateConflictRefusesForeignHolder(t *testing.T)
- TestCreateConflictRefusesOtherTasksHolder · function · L263-L279 — func TestCreateConflictRefusesOtherTasksHolder(t *testing.T)
