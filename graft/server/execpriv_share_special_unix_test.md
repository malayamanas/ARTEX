# server/execpriv_share_special_unix_test.go

- makeStaleSocket · function · L20-L31 — func makeStaleSocket(t *testing.T, path string)
- lstatMode · function · L33-L40 — func lstatMode(t *testing.T, path string) (fs.FileMode, uint32)
- TestShareWithExecGroupSkipsSocketsAndFIFOs · function · L45-L89 — func TestShareWithExecGroupSkipsSocketsAndFIFOs(t *testing.T)
- TestShareWithExecGroupSkipsSpecialRoot · function · L93-L110 — func TestShareWithExecGroupSkipsSpecialRoot(t *testing.T)
- TestPermissionCacheFileRootToleratesChangedTree · function · L115-L129 — func TestPermissionCacheFileRootToleratesChangedTree(t *testing.T)
