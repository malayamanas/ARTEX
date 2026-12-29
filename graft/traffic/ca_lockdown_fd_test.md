# traffic/ca_lockdown_fd_test.go

- outsideCA · function · L15-L26 — func outsideCA(t *testing.T) string
- wantKeyMode · function · L28-L37 — func wantKeyMode(t *testing.T, path string, want os.FileMode)
- openRefuses · function · L40-L50 — func openRefuses(t *testing.T, dir, victim, what string)
- TestOpenRefusesSymlinkedCAKey · function · L53-L63 — func TestOpenRefusesSymlinkedCAKey(t *testing.T)
- TestOpenRefusesHardlinkedCAKey · function · L66-L76 — func TestOpenRefusesHardlinkedCAKey(t *testing.T)
- TestOpenRefusesSymlinkedCADir · function · L79-L86 — func TestOpenRefusesSymlinkedCADir(t *testing.T)
- wantAbsent · function · L89-L96 — func wantAbsent(t *testing.T, path string)
- TestOpenCreatesNoCAThroughSymlinkedCADir · function · L100-L114 — func TestOpenCreatesNoCAThroughSymlinkedCADir(t *testing.T)
- TestOpenCreatesNoCAThroughDanglingSymlink · function · L118-L138 — func TestOpenCreatesNoCAThroughDanglingSymlink(t *testing.T)
- TestOpenRefusesSymlinkedTrafficDir · function · L143-L161 — func TestOpenRefusesSymlinkedTrafficDir(t *testing.T)
- TestOpenRefusesNonDirectoryTrafficDir · function · L164-L173 — func TestOpenRefusesNonDirectoryTrafficDir(t *testing.T)
