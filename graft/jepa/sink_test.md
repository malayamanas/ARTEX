# jepa/sink_test.go

- archiveName · function · L18-L20 — func archiveName(c *fakeClock) string
- leakyExchange · function · L23-L37 — func leakyExchange(id string) Exchange
- TestArchiveIsScrubbedAndPrivate · function · L42-L124 — func TestArchiveIsScrubbedAndPrivate(t *testing.T)
- TestArchiveTightensAnExistingFile · function · L127-L152 — func TestArchiveTightensAnExistingFile(t *testing.T)
- TestArchiveRefusesLinks · function · L155-L181 — func TestArchiveRefusesLinks(t *testing.T)
- TestSinkDropsInsteadOfWaiting · function · L185-L192 — func TestSinkDropsInsteadOfWaiting(t *testing.T)
- TestRecordingNeedsADirectory · function · L194-L198 — func TestRecordingNeedsADirectory(t *testing.T)
- TestSinkBuffersAndFlushes · function · L202-L231 — func TestSinkBuffersAndFlushes(t *testing.T)
- TestSinkCapCountsBufferedBytes · function · L236-L279 — func TestSinkCapCountsBufferedBytes(t *testing.T)
- TestArchiveRotatesFullLegacyShardWithoutDeletingIt · function · L284-L349 — func TestArchiveRotatesFullLegacyShardWithoutDeletingIt(t *testing.T)
- TestSinkRestartResumesHighestShard · function · L353-L400 — func TestSinkRestartResumesHighestShard(t *testing.T)
- TestOpenArchiveTruncatesIncompleteTail · function · L404-L444 — func TestOpenArchiveTruncatesIncompleteTail(t *testing.T)
- eofAtEndReaderAt · struct · L446-L446 — eofAtEndReaderAt
- ReadAt · method · L448-L457 — func (e eofAtEndReaderAt) ReadAt(p []byte, off int64) (int, error)
- TestReadAtFullAcceptsEOFOnExactEnd · function · L459-L472 — func TestReadAtFullAcceptsEOFOnExactEnd(t *testing.T)
