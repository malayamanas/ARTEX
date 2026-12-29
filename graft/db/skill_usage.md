# db/skill_usage.go

- SkillUsage · struct · L17-L26 — SkillUsage
- InsertSkillUsage · method · L30-L37 — func (d *DB) InsertSkillUsage(u *SkillUsage) error
- nullIfZero · function · L39-L44 — func nullIfZero(v int64) any
- SkillStat · struct · L47-L53 — SkillStat
- SkillStats · method · L58-L60 — func (d *DB) SkillStats() ([]SkillStat, error)
- skillStats · function · L62-L83 — func skillStats(tx *sql.Tx) ([]SkillStat, error)
- MissingSkillStats · method · L88-L92 — func (d *DB) MissingSkillStats(limit int) ([]SkillStat, error)
- missingSkillStats · function · L94-L118 — func missingSkillStats(tx *sql.Tx, limit int) ([]SkillStat, error)
- SkillCall · struct · L121-L127 — SkillCall
- RecentSkillCalls · method · L130-L153 — func (d *DB) RecentSkillCalls(skill string, limit int) ([]SkillCall, error)
- SkillCallsByTask · method · L157-L183 — func (d *DB) SkillCallsByTask(taskID int64) ([]SkillStat, error)
- scanSkillStat · function · L185-L193 — func scanSkillStat(rows *sql.Rows) (SkillStat, error)
- splitAgentKeys · function · L195-L200 — func splitAgentKeys(joined string) []string
- nullTimePtr · function · L202-L207 — func nullTimePtr(t sql.NullTime) *time.Time
