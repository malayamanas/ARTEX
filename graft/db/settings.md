# db/settings.go

- GetSetting · method · L20-L34 — func (d *DB) GetSetting(key string) (value string, ok bool, err error)
- sealSetting · function · L37-L42 — func sealSetting(key, value string) (string, error)
- SetSetting · method · L50-L57 — func (d *DB) SetSetting(key, value string) error
- SetSettingsAtomic · method · L61-L63 — func (d *DB) SetSettingsAtomic(ctx context.Context, values map[string]string) error
- SaveSettings · method · L67-L79 — func (d *DB) SaveSettings(ctx context.Context, values map[string]string, globalProxy *string) error
- upsertSettings · function · L81-L102 — func upsertSettings(ctx context.Context, q sqlExecQuerier, values map[string]string) error
- InsertSettingIfAbsent · method · L110-L125 — func (d *DB) InsertSettingIfAbsent(key, value string) (inserted bool, err error)
- RotatePassword · method · L132-L161 — func (d *DB) RotatePassword(userID int64, hash, versionKey, legacyKey string) (int64, error)
- InsertPassword · method · L173-L210 — func (d *DB) InsertPassword(username, hash, versionKey, legacyKey string) (version int64, inserted bool, err error)
- MovePasswordSetting · method · L231-L276 — func (d *DB) MovePasswordSetting(hashKey, versionKey, legacyKey, cutoffKey, username string) (moved bool, err error)
- recordLegacyCutoff · function · L281-L300 — func recordLegacyCutoff(tx *sql.Tx, cutoffKey, legacyKey string) error
- refuseLegacyTokens · function · L303-L312 — func refuseLegacyTokens(tx *sql.Tx, legacyKey string) error
- bumpPasswordVersion · function · L316-L326 — func bumpPasswordVersion(tx *sql.Tx, versionKey string) (int64, error)
- revokeSessionsOf · function · L329-L334 — func revokeSessionsOf(tx *sql.Tx, userID int64) error
- GetBool · method · L337-L343 — func (d *DB) GetBool(key string, def bool) bool
- SetBool · method · L346-L351 — func (d *DB) SetBool(key string, val bool) error
