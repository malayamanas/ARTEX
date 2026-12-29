# jepa/sink.go

- Transition · struct · L30-L42 — Transition
- sink · struct · L47-L56 — sink
- newSink · function · L58-L63 — func newSink(root *os.Root, now func() time.Time) *sink
- offer · method · L65-L71 — func (s *sink) offer(t Transition)
- close · method · L74-L77 — func (s *sink) close()
- run · method · L79-L369 — func (s *sink) run()
- shardName · function · L372-L377 — func shardName(d string, idx int) string
- openArchive · function · L385-L425 — func openArchive(root *os.Root, name string) (*os.File, int64, error)
- trimIncompleteArchiveTail · function · L430-L480 — func trimIncompleteArchiveTail(root *os.Root, name string, f *os.File, opened os.FileInfo) (int64, error)
- readAtFull · function · L484-L493 — func readAtFull(r io.ReaderAt, p []byte, off int64) error
