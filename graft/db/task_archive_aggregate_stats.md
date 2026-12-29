# db/task_archive_aggregate_stats.go

- taskArchiveAggregate · struct · L13-L23 — taskArchiveAggregate
- archiveJudgeDay · struct · L27-L31 — archiveJudgeDay
- readArchiveDashboard · function · L36-L51 — func readArchiveDashboard[T any](d *DB, read func(*sql.Tx) (T, error)) (T, error)
- archivedTaskAggregates · function · L53-L68 — func archivedTaskAggregates(tx *sql.Tx) ([]taskArchiveAggregate, error)
- normalizeArchivedFindingStats · function · L74-L94 — func normalizeArchivedFindingStats(item *taskArchiveAggregate)
- mergeAgentKeys · function · L96-L109 — func mergeAgentKeys(current, incoming []string) []string
- mergeArchivedSkillStats · function · L111-L150 — func mergeArchivedSkillStats(live []SkillStat, archived []taskArchiveAggregate, missing bool) []SkillStat
