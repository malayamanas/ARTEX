# server/killswitch_unix.go

- procEntry · struct · L18-L26 — procEntry
- readProcTable · function · L28-L91 — func readProcTable() []procEntry
- isZombie · method · L93-L95 — func (p procEntry) isZombie() bool
- hasUID · method · L97-L104 — func (p procEntry) hasUID(uid int) bool
- reapDirectChildren · function · L108-L108 — func reapDirectChildren()
- findLocalTaskPIDs · function · L112-L115 — func findLocalTaskPIDs(taskDir string, priv ExecPrivilege) []int
- findLocalTaskProcs · function · L119-L125 — func findLocalTaskProcs(taskDir string, priv ExecPrivilege) (pids, groups []int)
- resolveTaskDir · function · L129-L141 — func resolveTaskDir(taskDir string) string
- selectTaskProcs · function · L165-L227 — func selectTaskProcs(procs []procEntry, self, selfPGID int, taskDir string, priv ExecPrivilege) (pids, groups []int)
- KillLocalTaskProcesses · function · L234-L272 — func KillLocalTaskProcesses(taskDir string, priv ExecPrivilege) error
- signalTaskProcs · function · L276-L283 — func signalTaskProcs(pids, groups []int, sig syscall.Signal)
