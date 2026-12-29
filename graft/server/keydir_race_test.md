# server/keydir_race_test.go

- wantUntouched · function · L19-L37 — func wantUntouched(t *testing.T, path string, want os.FileMode, data string) bool
- raceLockDownKeyDir · function · L41-L70 — func raceLockDownKeyDir(t *testing.T, keyDir string, race func(), check func() bool)
- TestLockDownKeyDirKeyLinkRace · function · L75-L113 — func TestLockDownKeyDirKeyLinkRace(t *testing.T)
- TestLockDownKeyDirSymlinkSwapRace · function · L118-L147 — func TestLockDownKeyDirSymlinkSwapRace(t *testing.T)
