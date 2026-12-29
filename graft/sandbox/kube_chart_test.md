# sandbox/kube_chart_test.go

- TestKubeChartPolicy · function · L33-L50 — func TestKubeChartPolicy(t *testing.T)
- chartPolicy · struct · L53-L63 — chartPolicy
- chartHelm · function · L70-L80 — func chartHelm(t *testing.T) string
- helmTemplate · function · L84-L86 — func helmTemplate(helm string, values []string) ([]byte, error)
- helmTemplateArgs · function · L89-L115 — func helmTemplateArgs(helm string, flags, values []string) ([]byte, error)
- renderChartPolicy · function · L117-L172 — func renderChartPolicy(t *testing.T, helm string, values []string) chartPolicy
- checkChartPolicy · function · L174-L377 — func checkChartPolicy(t *testing.T, helm, serviceHost string, values []string)
- TestKubeChartRefuses · function · L381-L437 — func TestKubeChartRefuses(t *testing.T)
- TestKubeChartGuards · function · L441-L526 — func TestKubeChartGuards(t *testing.T)
- chartRequest · struct · L550-L557 — chartRequest
- TestKubeChartRequests · function · L566-L588 — func TestKubeChartRequests(t *testing.T)
- recordChartRequests · function · L590-L757 — func recordChartRequests(t *testing.T, envFile string) []chartRequest
- jsonCopy · function · L759-L769 — func jsonCopy(t *testing.T, v map[string]any) map[string]any
- TestKubeChartLandlockMode · function · L774-L786 — func TestKubeChartLandlockMode(t *testing.T)
- TestKubeChartSELinuxLevel · function · L793-L910 — func TestKubeChartSELinuxLevel(t *testing.T)
- rendered · struct · L798-L802 — rendered
- TestKubeChartSELinuxLevelRefuses · function · L932-L972 — func TestKubeChartSELinuxLevelRefuses(t *testing.T)
- TestKubeConfigSELinuxLevel · function · L977-L1004 — func TestKubeConfigSELinuxLevel(t *testing.T)
