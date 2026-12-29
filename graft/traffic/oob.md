# traffic/oob.go

- SetOOBStore · method · L14-L19 — func (t *Traffic) SetOOBStore(store *oob.Store)
- truncateOOBRunes · function · L21-L27 — func truncateOOBRunes(s string, max int) string
- splitOOBAuthority · function · L29-L38 — func splitOOBAuthority(raw string) (host, port string)
- oobHostMatches · function · L40-L52 — func oobHostMatches(hostName, originHost string, includeSub bool, port string) bool
- oobPassiveSignals · function · L54-L107 — func oobPassiveSignals(st *oob.Store, taskIDs []int64, hostName, port string, includeSub bool, displayHost string) []PassiveSignal
