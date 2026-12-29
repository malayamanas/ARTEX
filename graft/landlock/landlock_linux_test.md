# landlock/landlock_linux_test.go

- TestDirectoryGrantValidation · function · L31-L91 — func TestDirectoryGrantValidation(t *testing.T)
- TestPolicyEnforcesReadWriteExecute · function · L98-L226 — func TestPolicyEnforcesReadWriteExecute(t *testing.T)
- restrictedRole · function · L231-L352 — func restrictedRole(t *testing.T)
- descendantRole · function · L355-L375 — func descendantRole(t *testing.T)
- testRules · function · L387-L397 — func testRules(root, exe string) []landlock.Rule
- fixture · function · L399-L412 — func fixture(role, root, owner string) *exec.Cmd
- writeFile · function · L414-L419 — func writeFile(t *testing.T, path, content string)
- runAttachment · function · L421-L428 — func runAttachment(path string) error
