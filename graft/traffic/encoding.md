# traffic/encoding.go

- decodeBody · function · L23-L28 — func decodeBody(header http.Header, body []byte, limit int) (out []byte, ok bool)
- newDeflateReader · function · L33-L41 — func newDeflateReader(r io.Reader) (io.Reader, error)
- decodeBodyReader · function · L45-L48 — func decodeBodyReader(header http.Header, body io.Reader, limit int) (out []byte, ok bool)
- singleContentEncoding · function · L52-L70 — func singleContentEncoding(header http.Header) (string, bool)
- decodeBodyFull · function · L74-L106 — func decodeBodyFull(header http.Header, body io.Reader, limit int) (out []byte, complete, ok bool)
- indexBody · function · L111-L116 — func indexBody(header http.Header, body []byte) (text string, ok bool)
- indexBodyReader · function · L118-L132 — func indexBodyReader(header http.Header, body io.Reader) (text string, ok bool)
