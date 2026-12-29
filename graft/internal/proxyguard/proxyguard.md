# internal/proxyguard/proxyguard.go

- EchoMethod · function · L29-L31 — func EchoMethod(method string) bool
- PlainName · function · L38-L38 — func PlainName(name string) string
- DropHeaders · function · L42-L48 — func DropHeaders(h http.Header, plain ...string)
- Slots · struct · L51-L51 — Slots
- Acquire · method · L55-L62 — func (s *Slots) Acquire(limit int) (release func(), ok bool)
- Open · method · L65-L65 — func (s *Slots) Open() int
- Idle · struct · L68-L71 — Idle
- WatchIdle · function · L75-L77 — func WatchIdle(after time.Duration, expire func()) *Idle
- Stop · method · L80-L80 — func (i *Idle) Stop()
- Reader · method · L83-L83 — func (i *Idle) Reader(r io.Reader) io.Reader
- activeReader · struct · L85-L88 — activeReader
- Read · method · L90-L98 — func (a *activeReader) Read(p []byte) (int, error)
