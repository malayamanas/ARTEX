# traffic/stream_evidence.go

- StreamTranscript · method · L31-L87 — func (t *Traffic) StreamTranscript(ctx context.Context, id string) (c2s, s2c []byte, ok bool, err error)
- side · struct · L38-L42 — side
- messageBlob · method · L90-L104 — func (t *Traffic) messageBlob(hash string) ([]byte, error)
- trimIncompleteUTF8Tail · function · L111-L130 — func trimIncompleteUTF8Tail(b []byte) []byte
- transcriptText · function · L134-L139 — func transcriptText(b []byte) []byte
- transcriptHeaderText · function · L142-L147 — func transcriptHeaderText(b []byte) []byte
