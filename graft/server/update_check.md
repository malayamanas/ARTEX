# server/update_check.go

- updateCheckEnabled · function · L21-L27 — func updateCheckEnabled() bool
- updateCheck · struct · L31-L37 — updateCheck
- newerVersion · method · L43-L60 — func (u *updateCheck) newerVersion(ctx context.Context, now time.Time, current string) string
- fetchLatestRelease · function · L64-L86 — func fetchLatestRelease(ctx context.Context) (string, error)
- versionLess · function · L91-L103 — func versionLess(a, b string) bool
- parseVersion · function · L105-L123 — func parseVersion(s string) ([3]int, bool)
