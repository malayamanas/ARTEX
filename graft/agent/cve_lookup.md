# agent/cve_lookup.go

- cveLookupEntry · struct · L39-L42 — cveLookupEntry
- cveLookupClient · struct · L46-L56 — cveLookupClient
- newCVELookupClient · function · L58-L83 — func newCVELookupClient(client *http.Client, baseURL string, maxBytes int64, ttl time.Duration) *cveLookupClient
- requestClient · method · L85-L144 — func (c *cveLookupClient) requestClient(ctx context.Context, proxy, caCert string) (*http.Client, func(), error)
- defaultCVELookupClient · function · L146-L148 — func defaultCVELookupClient() *cveLookupClient
- normalizeCVELookupID · function · L150-L165 — func normalizeCVELookupID(raw string) (id, path string, err error)
- lookup · method · L167-L169 — func (c *cveLookupClient) lookup(ctx context.Context, rawID string) (string, error)
- lookupVia · method · L171-L308 — func (c *cveLookupClient) lookupVia(ctx context.Context, rawID, proxy, caCert string) (string, error)
- fetchedRecord · struct · L229-L232 — fetchedRecord
- cveLookup · method · L310-L312 — func (t *ToolSet) cveLookup() actool.CoreTool
- cveLookupTool · function · L314-L316 — func cveLookupTool(client *cveLookupClient) actool.CoreTool
- cveLookupToolVia · function · L318-L335 — func cveLookupToolVia(client *cveLookupClient, proxy, caCert string) actool.CoreTool
- cveLookupResult · function · L337-L353 — func cveLookupResult(env dataEnvelope, cveID, record string) actool.Result
- framedCVELookupError · function · L355-L358 — func framedCVELookupError(err error) actool.Result
