# server/target_redirect_test.go

- redirectingServer · function · L21-L30 — func redirectingServer(t *testing.T, location string) (srv *httptest.Server, hits *atomic.Int64, key string)
- decide · function · L32-L37 — func decide(t *testing.T, g *gateServer, id int64, decision string)
- TestCustomHTTPRedirectTargetGated · function · L42-L88 — func TestCustomHTTPRedirectTargetGated(t *testing.T)
- TestCustomToolTestEndpointRedirectUngated · function · L92-L113 — func TestCustomToolTestEndpointRedirectUngated(t *testing.T)
- TestRedirectRequestSurvivesAndRetryPasses · function · L118-L162 — func TestRedirectRequestSurvivesAndRetryPasses(t *testing.T)
