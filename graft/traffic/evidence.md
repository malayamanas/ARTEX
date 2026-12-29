# traffic/evidence.go

- EvidenceExchange · struct · L23-L32 — EvidenceExchange
- ExchangeExists · method · L36-L49 — func (t *Traffic) ExchangeExists(ctx context.Context, id string) (bool, error)
- ExchangeExistsForTask · method · L55-L71 — func (t *Traffic) ExchangeExistsForTask(ctx context.Context, taskID int64, id string) (bool, error)
- ReadEvidence · method · L73-L88 — func (t *Traffic) ReadEvidence(ctx context.Context, ids []string, consume func(EvidenceExchange) error) error
- readEvidence · method · L90-L149 — func (t *Traffic) readEvidence(id string, consume func(EvidenceExchange) error) error
- splitLegacyEvidence · function · L151-L170 — func splitLegacyEvidence(r io.Reader) (string, io.Reader, error)
- LatestProbeResponse · method · L174-L231 — func (t *Traffic) LatestProbeResponse(host, path string, sinceTS int64) (status int, length int64, bodyHash string, ok bool, err error)
