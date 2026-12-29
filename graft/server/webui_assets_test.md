# server/webui_assets_test.go

- webuiTestFS · function · L14-L19 — func webuiTestFS() fstest.MapFS
- TestServeWebAssetGzipAndValidators · function · L23-L76 — func TestServeWebAssetGzipAndValidators(t *testing.T)
- TestServeWebAssetConditional · function · L78-L98 — func TestServeWebAssetConditional(t *testing.T)
- TestServeWebAssetHonoursEncodingAndCachePolicy · function · L100-L138 — func TestServeWebAssetHonoursEncodingAndCachePolicy(t *testing.T)
- bothRepresentations · function · L142-L166 — func bothRepresentations(t *testing.T, fsys fstest.MapFS) (rawETag, gzETag string, rawBody, gzBody []byte)
- TestServeWebAssetPerRepresentationETag · function · L171-L222 — func TestServeWebAssetPerRepresentationETag(t *testing.T)
- request · struct · L182-L188 — request
- TestServeWebAssetConditionalIsPerRepresentation · function · L227-L256 — func TestServeWebAssetConditionalIsPerRepresentation(t *testing.T)
- conditional · struct · L231-L236 — conditional
- TestServeWebAssetMissing · function · L258-L262 — func TestServeWebAssetMissing(t *testing.T)
- TestGzipAcceptedPrecedenceAndQParams · function · L264-L286 — func TestGzipAcceptedPrecedenceAndQParams(t *testing.T)
