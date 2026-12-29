# cmd/artex/egress_guard_export_test.go

- runExportScopeScript · function · L26-L59 — func runExportScopeScript(t *testing.T, exportOutput string, exportExit int, extraArgs ...string) (listsDir, output string, err error)
- readEgressList · function · L61-L68 — func readEgressList(t *testing.T, listsDir, name string) string
- egressListEntries · function · L72-L84 — func egressListEntries(t *testing.T, listsDir, name string) []string
- assertEgressListsUnchanged · function · L86-L95 — func assertEgressListsUnchanged(t *testing.T, listsDir string)
- assertNoStagedEgressFiles · function · L97-L106 — func assertNoStagedEgressFiles(t *testing.T, listsDir string)
- TestExportScopeScriptReplacesLists · function · L108-L136 — func TestExportScopeScriptReplacesLists(t *testing.T)
- TestExportScopeScriptLeavesListsOnFailure · function · L140-L170 — func TestExportScopeScriptLeavesListsOnFailure(t *testing.T)
- TestExportScopeScriptRefusesDirectoryTarget · function · L175-L214 — func TestExportScopeScriptRefusesDirectoryTarget(t *testing.T)
- TestExportScopeScriptAllowEmpty · function · L216-L228 — func TestExportScopeScriptAllowEmpty(t *testing.T)
- TestExportEgressGuardScopeToLists · function · L232-L285 — func TestExportEgressGuardScopeToLists(t *testing.T)
