# sandbox/types.go

- ProxyName · function · L142-L142 — func ProxyName(taskID string) string
- PathGrant · struct · L180-L183 — PathGrant
- LandlockRule · method · L196-L208 — func (g PathGrant) LandlockRule() (landlock.Rule, error)
- ExecRequest · struct · L211-L234 — ExecRequest
- ExecCapture · struct · L237-L248 — ExecCapture
- ExecResponse · struct · L251-L266 — ExecResponse
- KillResponse · struct · L269-L271 — KillResponse
- CancelExecResponse · struct · L274-L276 — CancelExecResponse
- DeleteResponse · struct · L279-L281 — DeleteResponse
- workerGeneration · function · L286-L291 — func workerGeneration(backend, id string) string
- IsWorkerGeneration · function · L294-L296 — func IsWorkerGeneration(generation string) bool
- HealthResponse · struct · L306-L336 — HealthResponse
- PolicyPath · struct · L339-L343 — PolicyPath
- PanelConfig · struct · L346-L350 — PanelConfig
- ModeFromEnv · function · L353-L363 — func ModeFromEnv() (string, error)
- CheckRunnerToken · function · L369-L374 — func CheckRunnerToken(token string) error
- PanelConfigFromEnv · function · L377-L395 — func PanelConfigFromEnv() (PanelConfig, error)
- IsUnavailable · function · L398-L400 — func IsUnavailable(err error) bool
