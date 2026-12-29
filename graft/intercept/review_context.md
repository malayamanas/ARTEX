# intercept/review_context.go

- ReviewBackground · struct · L16-L20 — ReviewBackground
- ReviewInput · struct · L24-L33 — ReviewInput
- reviewContextKey · struct · L35-L35 — reviewContextKey
- reviewEnvironment · struct · L36-L39 — reviewEnvironment
- WithReviewContext · function · L44-L46 — func WithReviewContext(ctx context.Context, workingDir string, background ReviewBackground) context.Context
- WithReviewWorkingDirectory · function · L51-L55 — func WithReviewWorkingDirectory(ctx context.Context, workingDir string) context.Context
- BuildReviewInput · function · L57-L73 — func BuildReviewInput(ctx context.Context, tool string, arguments json.RawMessage) (ReviewInput, error)
