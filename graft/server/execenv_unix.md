# server/execenv_unix.go

- nameSet · function · L46-L52 — func nameSet(names ...string) map[string]bool
- executorEnvAllowed · function · L62-L64 — func executorEnvAllowed(name string) bool
- executorEnv · function · L68-L80 — func executorEnv(env []string, keep map[string]bool) []string
- sealExecutorEnv · function · L84-L100 — func sealExecutorEnv() error
- agentProcessEnv · function · L104-L109 — func agentProcessEnv(p ExecPrivilege) []string
- withExecKeep · function · L113-L126 — func withExecKeep(p ExecPrivilege, env map[string]string) map[string]string
