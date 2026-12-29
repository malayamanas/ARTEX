# db/db_connect_timeout_test.go

- TestStartupConnectTimeoutDefaultAndOverride · function · L19-L54 — func TestStartupConnectTimeoutDefaultAndOverride(t *testing.T)
- assertPGXIdentity · function · L59-L76 — func assertPGXIdentity(t *testing.T, dsn string, want pgxConnIdentity)
- pgxConnIdentity · struct · L78-L81 — pgxConnIdentity
- TestWithConnectTimeout · function · L86-L208 — func TestWithConnectTimeout(t *testing.T)
- clearPGXEnv · function · L212-L219 — func clearPGXEnv(t *testing.T)
- assertConnectTimeout · function · L222-L231 — func assertConnectTimeout(t *testing.T, dsn string, want time.Duration)
- TestWithConnectTimeoutKeywordValue · function · L237-L366 — func TestWithConnectTimeoutKeywordValue(t *testing.T)
- TestKVNamesConnectTimeout · function · L372-L401 — func TestKVNamesConnectTimeout(t *testing.T)
- TestMaintenanceCreateFailure · function · L407-L449 — func TestMaintenanceCreateFailure(t *testing.T)
