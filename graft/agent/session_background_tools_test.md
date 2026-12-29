# agent/session_background_tools_test.go

- requireSandboxForTest · function · L24-L40 — func requireSandboxForTest(t *testing.T)
- requireSandboxOffForTest · function · L44-L60 — func requireSandboxOffForTest(t *testing.T)
- offeredTools · function · L64-L73 — func offeredTools(t *testing.T, p *captureToolNamesProvider) map[string]bool
- assertNoBackgroundTaskTools · function · L75-L83 — func assertNoBackgroundTaskTools(t *testing.T, p *captureToolNamesProvider)
- TestProductionSessionsOfferNoBackgroundTaskTools · function · L85-L201 — func TestProductionSessionsOfferNoBackgroundTaskTools(t *testing.T)
- TestSessionsWithoutBashOfferNoBackgroundTaskTools · function · L207-L247 — func TestSessionsWithoutBashOfferNoBackgroundTaskTools(t *testing.T)
- TestHasShellTool · function · L249-L262 — func TestHasShellTool(t *testing.T)
- TestInteractiveShellWithoutBashKeepsTaskManager · function · L266-L279 — func TestInteractiveShellWithoutBashKeepsTaskManager(t *testing.T)
- TestNoDirectNormaSessions · function · L285-L317 — func TestNoDirectNormaSessions(t *testing.T)
