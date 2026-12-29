# server/workspace_read_delete_root_test.go

- mustRelSymlinkTarget · function · L16-L27 — func mustRelSymlinkTarget(t *testing.T, linkPath, intendedTarget string) string
- verifySwappedSymlinkTarget · function · L29-L48 — func verifySwappedSymlinkTarget(t *testing.T, dir, target string)
- swapDirToSymlink · function · L54-L69 — func swapDirToSymlink(t *testing.T, dir, target string) func()
- wsDo · function · L71-L77 — func wsDo(t *testing.T, method, target string, h http.HandlerFunc) *httptest.ResponseRecorder
- mustWriteFile · function · L79-L87 — func mustWriteFile(t *testing.T, path, content string)
- TestWorkspaceReadRootConfined · function · L93-L131 — func TestWorkspaceReadRootConfined(t *testing.T)
- TestWorkspaceListRootConfined · function · L134-L176 — func TestWorkspaceListRootConfined(t *testing.T)
- TestWorkspaceDownloadRootConfined · function · L180-L221 — func TestWorkspaceDownloadRootConfined(t *testing.T)
- TestWorkspaceDeleteRootConfined · function · L226-L268 — func TestWorkspaceDeleteRootConfined(t *testing.T)
- TestWorkspaceDeniedPrefixSwapRefused · function · L276-L358 — func TestWorkspaceDeniedPrefixSwapRefused(t *testing.T)
- swapPinnedDirToSymlink · function · L364-L383 — func swapPinnedDirToSymlink(t *testing.T, dir, target string) func()
- TestWsDeletePostVerifyParentSwapRefused · function · L389-L433 — func TestWsDeletePostVerifyParentSwapRefused(t *testing.T)
