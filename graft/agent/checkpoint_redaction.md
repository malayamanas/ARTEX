# agent/checkpoint_redaction.go

- splitCheckpointSegments · function · L20-L80 — func splitCheckpointSegments(s string) []string
- checkpointLineIsCommand · function · L82-L144 — func checkpointLineIsCommand(line string) bool
- redactCheckpointText · function · L155-L163 — func redactCheckpointText(s string) string
- redactCheckpointCLIFlags · function · L165-L207 — func redactCheckpointCLIFlags(s string) string
- checkpointFlagAllowed · function · L209-L230 — func checkpointFlagAllowed(s string, start int, flag, arg string) bool
- checkpointCommandBefore · function · L235-L340 — func checkpointCommandBefore(s string, pos int) string
- unwrapCheckpointWrapper · function · L351-L378 — func unwrapCheckpointWrapper(words []string, i int, base string) (int, bool)
- checkpointSegmentIsCommand · function · L380-L403 — func checkpointSegmentIsCommand(words []string) bool
- checkpointHTTPCommand · function · L405-L411 — func checkpointHTTPCommand(base string) bool
- timeoutDuration · function · L413-L448 — func timeoutDuration(word string) bool
- skipWrapperOptions · function · L450-L475 — func skipWrapperOptions(words []string, start int, valueOpts map[string]bool) int
- shellAssignment · function · L477-L488 — func shellAssignment(word string) bool
