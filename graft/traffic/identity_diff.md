# traffic/identity_diff.go

- IdentityDiff · struct · L29-L40 — IdentityDiff
- identityCapture · struct · L42-L50 — identityCapture
- DiffIdentity · method · L55-L147 — func (t *Traffic) DiffIdentity(ctx context.Context, baselineID, comparisonID string) (IdentityDiff, error)
- diffJSONPaths · function · L152-L246 — func diffJSONPaths(left, right any) ([]string, bool)
- identityResponseBody · function · L250-L297 — func identityResponseBody(r io.Reader, encoding string) ([]byte, error)
- identityJSON · function · L299-L307 — func identityJSON(body []byte) (any, bool)
- identityDiffTool · method · L309-L355 — func (t *Traffic) identityDiffTool(scope TaskScope) actool.CoreTool
- contentEncodingHeader · function · L359-L367 — func contentEncodingHeader(headers []HARHeader) string
