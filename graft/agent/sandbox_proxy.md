# agent/sandbox_proxy.go

- sandboxProxyEntry · struct · L11-L15 — sandboxProxyEntry
- recordSandboxProxyName · function · L26-L42 — func recordSandboxProxyName(taskID, name string)
- recordSandboxProxy · function · L56-L81 — func recordSandboxProxy(taskID string, revision int64, hosts ...string)
- isSandboxProxy · function · L85-L97 — func isSandboxProxy(taskID int64, raw string) bool
- isADBEndpoint · function · L99-L101 — func isADBEndpoint(v string) bool
- sandboxProxyHosts · function · L107-L119 — func sandboxProxyHosts(taskID int64) []string
- notSandboxProxy · function · L121-L126 — func notSandboxProxy(taskID int64, v string) string
- sandboxProxyKey · function · L128-L137 — func sandboxProxyKey(raw string) (string, bool)
