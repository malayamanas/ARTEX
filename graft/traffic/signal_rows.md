# traffic/signal_rows.go

- signalRow · struct · L21-L36 — signalRow
- rowHash · function · L42-L42 — func rowHash(s string) uint64
- rowHashes · function · L44-L50 — func rowHashes(ss []string) []uint64
- signalExchange · struct · L57-L63 — signalExchange
- scanSignalExchange · function · L65-L68 — func scanSignalExchange(rows *sql.Rows) (x signalExchange, err error)
- signalHostLabel · function · L72-L80 — func signalHostLabel(rowHost, displayHost, port string) string
- rowSignal · function · L84-L87 — func rowSignal(sig PassiveSignal) unique.Handle[PassiveSignal]
- parseSignalRow · method · L93-L194 — func (t *Traffic) parseSignalRow(ctx context.Context, x signalExchange, host string, leads bool, jsBudget *int) *signalRow
- signalURLPort · function · L198-L217 — func signalURLPort(rawURL string) string
- cleanPassiveSignal · function · L220-L224 — func cleanPassiveSignal(sig PassiveSignal) PassiveSignal
- signalFold · struct · L227-L231 — signalFold
- foldSignalRows · function · L236-L323 — func foldSignalRows(rows []*signalRow, displayHost, port string, partial bool, oobSignals []PassiveSignal) signalFold
