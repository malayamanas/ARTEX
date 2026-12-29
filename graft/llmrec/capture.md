# llmrec/capture.go

- captureContextKey · struct · L11-L11 — captureContextKey
- Capture · struct · L29-L33 — Capture
- attempt · struct · L35-L39 — attempt
- NewCapture · function · L50-L53 — func NewCapture(ctx context.Context) (context.Context, *Capture)
- CaptureFrom · function · L58-L64 — func CaptureFrom(ctx context.Context) *Capture
- SetRequest · method · L68-L77 — func (c *Capture) SetRequest(body string)
- TeeResponse · method · L82-L95 — func (c *Capture) TeeResponse(status int, rc io.ReadCloser) io.ReadCloser
- RawRequest · method · L98-L105 — func (c *Capture) RawRequest() string
- RawResponse · method · L111-L133 — func (c *Capture) RawResponse() string
- Attempt · struct · L136-L139 — Attempt
- Attempts · method · L144-L155 — func (c *Capture) Attempts() []Attempt
- teeBody · struct · L159-L163 — teeBody
- Read · method · L165-L181 — func (t *teeBody) Read(p []byte) (int, error)
- Close · method · L183-L183 — func (t *teeBody) Close() error
