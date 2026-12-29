# egress/checkpoint.go

- BotCheckpoint · struct · L14-L17 — BotCheckpoint
- Error · method · L19-L21 — func (c BotCheckpoint) Error() string
- DetectBotCheckpoint · function · L26-L43 — func DetectBotCheckpoint(statusCode int, h http.Header, bodyPrefix string) (BotCheckpoint, bool)
- botCheckpointStatus · function · L45-L47 — func botCheckpointStatus(code int) bool
- checkpointHeader · function · L51-L66 — func checkpointHeader(h http.Header, name, value string) bool
- detectResponseBotCheckpoint · function · L70-L80 — func detectResponseBotCheckpoint(resp *http.Response) (BotCheckpoint, bool)
- checkpointBody · struct · L82-L86 — checkpointBody
- Read · method · L88-L98 — func (b *checkpointBody) Read(p []byte) (int, error)
