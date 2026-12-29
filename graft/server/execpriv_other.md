# server/execpriv_other.go

- execPrivilegeSupported · function · L17-L17 — func execPrivilegeSupported() bool
- serverIsRoot · function · L19-L19 — func serverIsRoot() bool
- applyExecCredential · function · L21-L21 — func applyExecCredential(c *exec.Cmd, p ExecPrivilege)
- agentProcessEnv · function · L23-L23 — func agentProcessEnv(p ExecPrivilege) []string
- withExecKeep · function · L25-L25 — func withExecKeep(p ExecPrivilege, env map[string]string) map[string]string
- prepareExecScript · function · L27-L27 — func prepareExecScript(p ExecPrivilege, path string) error
- makeSourceStagingDir · function · L29-L29 — func makeSourceStagingDir(p ExecPrivilege, base, dir string) error
- shareRestoredTaskDir · function · L31-L31 — func shareRestoredTaskDir(p ExecPrivilege, taskDir string) error
- shareRestoredSpillDir · function · L33-L33 — func shareRestoredSpillDir(p ExecPrivilege, dir string) error
- PrepareExecPrivilege · function · L36-L41 — func PrepareExecPrivilege(p *ExecPrivilege, dataDir, keyDir, configPath string) error
- InstallBashShim · function · L44-L49 — func InstallBashShim(p ExecPrivilege) error
- RunExecShimIfRequested · function · L52-L52 — func RunExecShimIfRequested(argv []string)
