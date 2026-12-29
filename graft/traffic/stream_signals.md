# traffic/stream_signals.go

- streamRef · struct · L26-L29 — streamRef
- rowStream · struct · L32-L37 — rowStream
- newestStreams · function · L40-L48 — func newestStreams(rows []*signalRow) []*signalRow
- streamProtocol · function · L51-L59 — func streamProtocol(mime string) string
- scanStreams · method · L66-L90 — func (t *Traffic) scanStreams(ctx context.Context, streams []*signalRow) (ids []string, stamp int64, ok bool)
- streamStamp · method · L94-L103 — func (t *Traffic) streamStamp(ctx context.Context, ids ...string) (sum int64, err error)
- streamsUnchanged · method · L105-L108 — func (t *Traffic) streamsUnchanged(ctx context.Context, cached signalCacheEntry) bool
- streamSignals · method · L123-L218 — func (t *Traffic) streamSignals(ctx context.Context, ref streamRef, budget *int) ([]unique.Handle[PassiveSignal], error)
- streamAPI · struct · L222-L226 — streamAPI
- add · method · L228-L233 — func (a *streamAPI) add(name string)
- readStreamAPI · function · L250-L304 — func readStreamAPI(payload []byte, received bool, rpc, graphql *streamAPI)
- jsonString · function · L307-L311 — func jsonString(raw json.RawMessage) string
