# server/execpriv_cache_unix.go

- execPermissionCache · struct · L35-L40 — execPermissionCache
- openExecPermissionCache · function · L42-L78 — func openExecPermissionCache(dataDir string) (*execPermissionCache, error)
- execPermissionStartupError · function · L87-L96 — func execPermissionStartupError(path string, err error) error
- share · method · L102-L166 — func (c *execPermissionCache) share(path string, gid int, migrate func() error) error
- execPermissionSignature · function · L168-L178 — func execPermissionSignature(path string) (os.FileInfo, string, error)
- matches · method · L180-L196 — func (c *execPermissionCache) matches(name, signature string) bool
