# server/settings_validate_test.go

- settingsTestServer · function · L23-L39 — func settingsTestServer(t *testing.T) (*Server, *sql.DB)
- TestPutSettingsRejectsBeforeWrite · function · L41-L86 — func TestPutSettingsRejectsBeforeWrite(t *testing.T)
- TestPutSettingsStoreFailureIs500 · function · L88-L111 — func TestPutSettingsStoreFailureIs500(t *testing.T)
- storedSettings · function · L113-L132 — func storedSettings(t *testing.T, d *sql.DB) map[string]string
- TestPutSettingsRejectsUnstorableText · function · L134-L177 — func TestPutSettingsRejectsUnstorableText(t *testing.T)
- TestPutSettingsStoreFailureChangesNothing · function · L181-L229 — func TestPutSettingsStoreFailureChangesNothing(t *testing.T)
- TestPutSettingsStoreFailureKeepsGlobalProxy · function · L233-L308 — func TestPutSettingsStoreFailureKeepsGlobalProxy(t *testing.T)
- TestPutSettingsKeepsConcurrencyLimitWhileOff · function · L311-L326 — func TestPutSettingsKeepsConcurrencyLimitWhileOff(t *testing.T)
- TestPutSettingsConcurrentPartialUpdates · function · L330-L408 — func TestPutSettingsConcurrentPartialUpdates(t *testing.T)
- settingsSandboxHealthStub · struct · L410-L412 — settingsSandboxHealthStub
- Health · method · L414-L416 — func (c *settingsSandboxHealthStub) Health(ctx context.Context) (sandbox.HealthResponse, error)
- Exec · method · L417-L419 — func (*settingsSandboxHealthStub) Exec(context.Context, string, sandbox.ExecRequest) (sandbox.ExecResponse, error)
- CancelExec · method · L420-L420 — func (*settingsSandboxHealthStub) CancelExec(context.Context, string, string) error
- Kill · method · L421-L423 — func (*settingsSandboxHealthStub) Kill(context.Context, string) (sandbox.KillResponse, error)
- Delete · method · L424-L426 — func (*settingsSandboxHealthStub) Delete(context.Context, string) (sandbox.DeleteResponse, error)
- TestSettingsPayloadSandboxUpstreamProxy · function · L428-L545 — func TestSettingsPayloadSandboxUpstreamProxy(t *testing.T)
