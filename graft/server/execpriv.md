# server/execpriv.go

- ExecPrivilege · struct · L37-L45 — ExecPrivilege
- ResolveExecPrivilege · function · L51-L67 — func ResolveExecPrivilege(uid, gid int, explicit bool) (ExecPrivilege, error)
- unavailable · method · L71-L77 — func (p ExecPrivilege) unavailable(explicit bool, why string) (ExecPrivilege, error)
- logExecOnce · function · L82-L87 — func logExecOnce(format string, args ...any)
- execIDString · function · L90-L90 — func execIDString(id uint32) string
- WithSharedBrowser · function · L99-L101 — func WithSharedBrowser(on bool) Option
- WithSharedBrowserHeaded · function · L106-L108 — func WithSharedBrowserHeaded(on bool) Option
- WithSharedBrowserLockTimeout · function · L112-L118 — func WithSharedBrowserLockTimeout(d time.Duration) Option
- WithExecPrivilege · function · L122-L124 — func WithExecPrivilege(p ExecPrivilege) Option
- execDropCommand · function · L129-L139 — func execDropCommand(p ExecPrivilege, command string, args []string) (string, []string, error)
