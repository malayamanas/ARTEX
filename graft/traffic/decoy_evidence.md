# traffic/decoy_evidence.go

- SuspectedDecoys · method · L30-L85 — func (t *Traffic) SuspectedDecoys(ctx context.Context, taskID int64, ids []string) (map[string]string, error)
- exchangeMarks · method · L89-L98 — func (t *Traffic) exchangeMarks(ctx context.Context, opts SignalOptions, taskID int64) (decoyScan, error)
- guessedDecoyWithBaseline · method · L107-L451 — func (t *Traffic) guessedDecoyWithBaseline(ctx context.Context, taskID int64, authority, targetID string, rowID int64) (string, error)
- pathSamples · struct · L275-L278 — pathSamples
- markExchanges · function · L454-L465 — func markExchanges(marks map[string]string, records []decoyRow, decoys map[string][]string, honeypot *PassiveSignal)
