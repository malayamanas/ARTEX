# db/migrate.go

- migrationsFS · function · L30-L36 — func migrationsFS() fs.FS
- migration · struct · L55-L62 — migration
- loadMigrations · function · L66-L110 — func loadMigrations(fsys fs.FS) ([]migration, error)
- migrationDependencies · function · L127-L194 — func migrationDependencies(sql string) ([]string, error)
- orderMigrations · function · L196-L230 — func orderMigrations(ordered, named []migration) ([]migration, error)
- applyMigrations · function · L241-L277 — func applyMigrations(ctx context.Context, conn *sql.Conn, fsys fs.FS) error
- pendingMigrations · function · L281-L341 — func pendingMigrations(plan, history []migration) ([]migration, error)
- applyMigration · function · L343-L364 — func applyMigration(ctx context.Context, conn *sql.Conn, m migration) error
- execEmbeddedMigration · method · L367-L373 — func (d *DB) execEmbeddedMigration(name string) error
- execSchemaDDL · method · L377-L390 — func (d *DB) execSchemaDDL(ddl string) error
