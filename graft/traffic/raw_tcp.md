# traffic/raw_tcp.go

- RawTCPStream · struct · L17-L32 — RawTCPStream
- RawTCPFilter · struct · L35-L40 — RawTCPFilter
- newRawTCPStreamID · method · L42-L45 — func (t *Traffic) newRawTCPStreamID(started time.Time) string
- spillRawDir · method · L51-L78 — func (t *Traffic) spillRawDir(data []byte, previewCap int) (preview []byte, blobHash string)
- writeBlobAtomic · function · L83-L126 — func writeBlobAtomic(blobDir, blobPath, hash string, data []byte) error
- RecordRawTCPStream · method · L131-L189 — func (t *Traffic) RecordRawTCPStream(rec RawTCPCapture, previewBytes int) (string, error)
- GetRawTCPStream · method · L193-L217 — func (t *Traffic) GetRawTCPStream(id string) (*RawTCPStream, error)
- ListRawTCPStreams · method · L221-L283 — func (t *Traffic) ListRawTCPStreams(f RawTCPFilter) ([]RawTCPStream, int, error)
- CountRawTCPStreams · method · L287-L299 — func (t *Traffic) CountRawTCPStreams(host string) (int, error)
