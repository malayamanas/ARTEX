# server/isolation.go

- AllowUnisolatedFromEnv · function · L39-L41 — func AllowUnisolatedFromEnv() bool
- IsolationStatus · struct · L50-L54 — IsolationStatus
- WithIsolationStatus · function · L57-L59 — func WithIsolationStatus(st IsolationStatus) Option
- IsolationTargets · struct · L63-L71 — IsolationTargets
- EnforceIsolation · function · L77-L90 — func EnforceIsolation(goos string, p ExecPrivilege, selfTest error, allowUnisolated bool) (IsolationStatus, error)
- isolationRequired · function · L94-L96 — func isolationRequired(goos string, p ExecPrivilege) bool
- degradedBanner · function · L100-L116 — func degradedBanner(cause error, canIsolate bool) []string
- logDegradedBanner · function · L118-L122 — func logDegradedBanner(cause error, escaped bool)
- SecurityPostureCheck · struct · L125-L130 — SecurityPostureCheck
- SecurityStartupWarnings · function · L134-L162 — func SecurityStartupWarnings(c SecurityPostureCheck) []string
- LogSecurityStartupWarnings · function · L165-L177 — func LogSecurityStartupWarnings(c SecurityPostureCheck)
