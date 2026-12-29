# db/commands.go

- CommandRecord · struct · L11-L20 — CommandRecord
- toolPairJoin · function · L36-L53 — func toolPairJoin(from, to, toKind, fromKind, normal, replayed string) string
- commandFilter · function · L58-L74 — func commandFilter(expID *int64, q string) (string, []any, int)
- ToolStat · struct · L77-L81 — ToolStat
- ToolStats · method · L86-L111 — func (d *DB) ToolStats(expID *int64, q string) ([]ToolStat, error)
- ListCommands · method · L116-L160 — func (d *DB) ListCommands(expID *int64, q string, page, size int) ([]CommandRecord, int, error)
- LLMRecord · struct · L163-L187 — LLMRecord
- EnsureLLMRecordsTable · method · L194-L196 — func (d *DB) EnsureLLMRecordsTable() error
- InsertLLMRecord · method · L202-L211 — func (d *DB) InsertLLMRecord(r *LLMRecord) error
- ListLLMRecords · method · L214-L269 — func (d *DB) ListLLMRecords(model, session, task string, page, size int) ([]LLMRecord, int, error)
- ModelTokenStat · struct · L274-L281 — ModelTokenStat
- LLMTask · struct · L284-L287 — LLMTask
- LLMTasks · method · L291-L307 — func (d *DB) LLMTasks() ([]LLMTask, error)
- DeleteLLMRecords · method · L311-L317 — func (d *DB) DeleteLLMRecords(task string) (int64, error)
- GetLLMRecord · method · L320-L338 — func (d *DB) GetLLMRecord(id int64) (*LLMRecord, error)
- nullIfEmpty · function · L340-L345 — func nullIfEmpty(s string) any
