# db/secrets_test.go

- TestSecretBoxCrypto · function · L18-L59 — func TestSecretBoxCrypto(t *testing.T)
- secretRows · struct · L61-L61 — secretRows
- secretFixture · function · L84-L137 — func secretFixture(t *testing.T, d *DB, legacy bool) (r secretRows)
- rawSecrets · function · L140-L167 — func rawSecrets(t *testing.T, d *DB, r secretRows) string
- assertPlainReads · function · L170-L206 — func assertPlainReads(t *testing.T, d *DB, r secretRows)
- TestSecretsAtRestWriteRead · function · L208-L220 — func TestSecretsAtRestWriteRead(t *testing.T)
- TestSecretsBackfillLegacyAndKeyChecks · function · L222-L324 — func TestSecretsBackfillLegacyAndKeyChecks(t *testing.T)
- encryptedCount · function · L327-L338 — func encryptedCount(t *testing.T, d *DB, dir string) int
- TestSecretSettingsEmptyAndClear · function · L342-L383 — func TestSecretSettingsEmptyAndClear(t *testing.T)
