# server/isolation_unix.go

- isolationProbeSpec · struct · L35-L47 — isolationProbeSpec
- isolationProbeDB · struct · L49-L54 — isolationProbeDB
- isolationProbeReport · struct · L57-L59 — isolationProbeReport
- IsolationSelfTest · function · L65-L86 — func IsolationSelfTest(p ExecPrivilege, t IsolationTargets) error
- LockDownKeyDir · function · L98-L134 — func LockDownKeyDir(keyDir string) error
- LockDownCAKey · function · L144-L164 — func LockDownCAKey(dataDir string) error
- isolationSpec · function · L167-L196 — func isolationSpec(p ExecPrivilege, t IsolationTargets) isolationProbeSpec
- dsnProbeHosts · function · L200-L218 — func dsnProbeHosts(cfg *pgx.ConnConfig) []isolationProbeDB
- configDir · function · L220-L225 — func configDir(configPath string) string
- replaceableDirFailures · function · L232-L253 — func replaceableDirFailures(dirs []string, execUID, execGID uint32) []string
- parentReplaceable · function · L256-L266 — func parentReplaceable(mode fs.FileMode, uid, gid, execUID, execGID uint32) string
- skillTreeFailures · function · L279-L308 — func skillTreeFailures(root string, execUID, execGID uint32) []string
- secretOpenFailure · function · L312-L330 — func secretOpenFailure(actor, path string) string
- fileToolIsolationFailures · function · L333-L351 — func fileToolIsolationFailures(secrets []string) []string
- runIsolationProbe · function · L356-L381 — func runIsolationProbe(spec isolationProbeSpec) (isolationProbeReport, error)
- runIsolationProbeMain · function · L385-L395 — func runIsolationProbeMain()
- checkIsolationAsExecutor · function · L402-L452 — func checkIsolationAsExecutor(spec isolationProbeSpec) []string
- connectWithoutPassword · function · L458-L475 — func connectWithoutPassword(db *isolationProbeDB) error
