# sandbox/artexpot_regression_test.go

- TestArtexPotArtifactClassesStayContained · function · L32-L106 — func TestArtexPotArtifactClassesStayContained(t *testing.T)
- runContainmentProbe · function · L108-L151 — func runContainmentProbe(t *testing.T, backend *DockerBackend, taskA string) string
- assertContained · function · L153-L175 — func assertContained(t *testing.T, class, probe string)
- artifactClass · struct · L179-L185 — artifactClass
- writeFile · function · L187-L195 — func writeFile(t *testing.T, path, content string, mode os.FileMode)
- artifactClasses · function · L197-L296 — func artifactClasses(t *testing.T) []artifactClass
