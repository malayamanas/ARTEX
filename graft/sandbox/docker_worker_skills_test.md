# sandbox/docker_worker_skills_test.go

- workerBinds · function · L18-L21 — func workerBinds(t *testing.T, mounts []mountPair) []string
- workerBindsForInspect · function · L24-L27 — func workerBindsForInspect(t *testing.T, inspect map[string]any) []string
- workerBindsIn · function · L31-L105 — func workerBindsIn(t *testing.T, install string, inspect map[string]any) []string
- skillsBinds · function · L107-L115 — func skillsBinds(binds []string) []string
- TestWorkerMountsRunnerSkillsBindReadOnly · function · L119-L127 — func TestWorkerMountsRunnerSkillsBindReadOnly(t *testing.T)
- TestWorkerMountsRunnerSkillsVolumeReadOnly · function · L129-L144 — func TestWorkerMountsRunnerSkillsVolumeReadOnly(t *testing.T)
- TestWorkerSkipsRunnerSkillsVolumeWithoutMountSpec · function · L148-L155 — func TestWorkerSkipsRunnerSkillsVolumeWithoutMountSpec(t *testing.T)
- TestWorkerKeepsImageSkillsWithoutRunnerMount · function · L157-L163 — func TestWorkerKeepsImageSkillsWithoutRunnerMount(t *testing.T)
- TestWorkerSkipsRunnerSkillsVolumeSubpath · function · L167-L180 — func TestWorkerSkipsRunnerSkillsVolumeSubpath(t *testing.T)
- TestWorkerSkipsRunnerSkillsInArtexDirs · function · L182-L201 — func TestWorkerSkipsRunnerSkillsInArtexDirs(t *testing.T)
- TestWorkerSkipsRunnerSkillsBindInSystemDirs · function · L203-L214 — func TestWorkerSkipsRunnerSkillsBindInSystemDirs(t *testing.T)
- TestWorkerMountsRunnerSkillsBindUnderRoot · function · L218-L225 — func TestWorkerMountsRunnerSkillsBindUnderRoot(t *testing.T)
- TestWorkerSkipsRunnerSkillsBindInRootHome · function · L227-L240 — func TestWorkerSkipsRunnerSkillsBindInRootHome(t *testing.T)
- TestWorkerSkipsRunnerSkillsWithoutAbsoluteSource · function · L244-L262 — func TestWorkerSkipsRunnerSkillsWithoutAbsoluteSource(t *testing.T)
- TestWorkerSkipsRunnerSkillsSourceWithColon · function · L264-L271 — func TestWorkerSkipsRunnerSkillsSourceWithColon(t *testing.T)
- TestComposeRunnerSharesPanelSkills · function · L275-L318 — func TestComposeRunnerSharesPanelSkills(t *testing.T)
- service · struct · L276-L278 — service
