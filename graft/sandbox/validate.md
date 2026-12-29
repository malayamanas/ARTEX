# sandbox/validate.go

- isValidTaskID · function · L20-L38 — func isValidTaskID(id string) bool
- isValidEnvName · function · L40-L55 — func isValidEnvName(k string) bool
- toUpperFast · function · L57-L65 — func toUpperFast(s string) string
- ValidateTaskID · function · L76-L82 — func ValidateTaskID(id string) error
- isValidHexToken · function · L84-L95 — func isValidHexToken(s string) bool
- ValidateExecID · function · L98-L103 — func ValidateExecID(id string) error
- IsForbiddenEnvName · function · L107-L118 — func IsForbiddenEnvName(name string) bool
- isReservedEnvName · function · L127-L140 — func isReservedEnvName(name string) bool
- ValidateEnv · function · L144-L146 — func ValidateEnv(env map[string]string) error
- ValidateProfileEnv · function · L153-L155 — func ValidateProfileEnv(env map[string]string) error
- validateEnv · function · L157-L177 — func validateEnv(env map[string]string, allowWgetRC bool) error
- FilterPanelEnv · function · L181-L196 — func FilterPanelEnv(kvs []string) map[string]string
- ValidateExecRequest · function · L199-L285 — func ValidateExecRequest(req *ExecRequest) error
- filterScope · function · L294-L304 — func filterScope(entries []string, canon func(string) (string, bool)) (kept, dropped []string)
- joinedLen · function · L306-L312 — func joinedLen(entries []string) int
- canonScopeDomain · function · L314-L362 — func canonScopeDomain(d string) (string, bool)
- canonScopeCIDR · function · L367-L383 — func canonScopeCIDR(c string) (string, bool)
- validateCapture · function · L389-L425 — func validateCapture(c *ExecCapture) error
