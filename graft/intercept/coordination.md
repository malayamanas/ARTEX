# intercept/coordination.go

- coordinationErrorMarks · struct · L10-L14 — coordinationErrorMarks
- coordinationErrorMarksKey · struct · L16-L16 — coordinationErrorMarksKey
- coordinationCallKey · struct · L17-L17 — coordinationCallKey
- WithCoordinationErrorMarks · function · L20-L27 — func WithCoordinationErrorMarks(ctx context.Context) context.Context
- WithCoordinationCall · function · L30-L32 — func WithCoordinationCall(ctx context.Context, id string) context.Context
- markCoordinationError · function · L34-L50 — func markCoordinationError(ctx context.Context, toolName, text string)
- ConsumeCoordinationError · function · L54-L87 — func ConsumeCoordinationError(ctx context.Context, id, toolName, output string) bool
- coordinationOutputMatches · function · L89-L99 — func coordinationOutputMatches(output, raw string) bool
