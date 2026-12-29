# sandbox/landlock_policy.go

- ParseLandlockMode · function · L27-L38 — func ParseLandlockMode(raw string) (string, error)
- landlockActive · function · L43-L45 — func landlockActive(mode string) bool
- landlockExecFlag · function · L51-L56 — func landlockExecFlag(mode string) string
- LandlockDenialHint · function · L69-L75 — func LandlockDenialHint() string
- LandlockRenameHint · function · L82-L87 — func LandlockRenameHint() string
- ApplyLandlockHint · function · L93-L127 — func ApplyLandlockHint(res ExecResponse, mode string) ExecResponse
