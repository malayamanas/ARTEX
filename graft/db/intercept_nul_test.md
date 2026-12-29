# db/intercept_nul_test.go

- nulInput · function · L19-L29 — func nulInput(t *testing.T) []byte
- nulAudit · function · L31-L38 — func nulAudit(host string) *InterceptAudit
- checkNULRow · function · L41-L67 — func checkNULRow(t *testing.T, d *DB, id int64, host string) *InterceptDetail
- TestInterceptRowsTakeNULBytes · function · L72-L162 — func TestInterceptRowsTakeNULBytes(t *testing.T)
- TestInterceptInputTakesWhatJSONBRefuses · function · L167-L193 — func TestInterceptInputTakesWhatJSONBRefuses(t *testing.T)
- TestExemptionLogTakesNULBytes · function · L195-L219 — func TestExemptionLogTakesNULBytes(t *testing.T)
