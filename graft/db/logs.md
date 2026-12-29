# db/logs.go

- DBLog · struct · L11-L17 — DBLog
- InsertLog · method · L20-L22 — func (d *DB) InsertLog(level, tag, text string) (int64, error)
- InsertLogContext · method · L25-L32 — func (d *DB) InsertLogContext(ctx context.Context, level, tag, text string) (int64, error)
- RecentLogs · method · L35-L37 — func (d *DB) RecentLogs(limit int) ([]*DBLog, error)
- RecentLogsContext · method · L40-L45 — func (d *DB) RecentLogsContext(ctx context.Context, limit int) ([]*DBLog, error)
- ListLogsBefore · method · L48-L50 — func (d *DB) ListLogsBefore(beforeID int64, limit int) ([]*DBLog, error)
- ListLogsBeforeContext · method · L53-L59 — func (d *DB) ListLogsBeforeContext(ctx context.Context, beforeID int64, limit int) ([]*DBLog, error)
- logsOldestFirst · method · L61-L72 — func (d *DB) logsOldestFirst(ctx context.Context, q string, args ...any) ([]*DBLog, error)
