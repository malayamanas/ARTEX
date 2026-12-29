# server/pathconfine.go

- confinedPath · struct · L17-L22 — confinedPath
- isWithinRoot · function · L26-L43 — func isWithinRoot(realRoot, target string) bool
- resolveRealRoot · function · L46-L56 — func resolveRealRoot(root string) (string, error)
- splitRelSegments · function · L61-L92 — func splitRelSegments(rel string, trimLeadingSlash bool) ([]string, error)
- isNotDirErr · function · L94-L96 — func isNotDirErr(err error) bool
- resolveWithinRoot · function · L108-L185 — func resolveWithinRoot(root, rel string, trimLeadingSlash bool) (confinedPath, error)
- resolveSkillDir · function · L190-L199 — func resolveSkillDir(skillDir, name string) (confinedPath, error)
- resolveSkillFile · function · L203-L220 — func resolveSkillFile(skillDir, name, relFile string) (skillExists bool, cp confinedPath, err error)
- loadSkillsConfined · function · L225-L334 — func loadSkillsConfined(dir string) (*skill.Registry, error)
- safeEntry · struct · L235-L239 — safeEntry
- safeFSErr · function · L337-L360 — func safeFSErr(err error) string
