# agent/spill_read_test.go

- spillFixture · function · L17-L30 — func spillFixture(t *testing.T) (base string, as func(dir string) *confinedFixture)
- callAs · method · L32-L40 — func (f *confinedFixture) callAs(t *testing.T, run RunInfo, tool string, in map[string]any) actool.Result
- spillDenied · method · L44-L61 — func (f *confinedFixture) spillDenied(t *testing.T, run RunInfo, paths ...string)
- TestSpillDirReadable · function · L65-L103 — func TestSpillDirReadable(t *testing.T)
- TestSpillReadFromPersistedOutput · function · L106-L119 — func TestSpillReadFromPersistedOutput(t *testing.T)
- TestSpillDirReadOnly · function · L121-L145 — func TestSpillDirReadOnly(t *testing.T)
- TestSpillDirStaysConfined · function · L148-L211 — func TestSpillDirStaysConfined(t *testing.T)
