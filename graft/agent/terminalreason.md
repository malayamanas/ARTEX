# agent/terminalreason.go

- runTrace · struct · L14-L21 — runTrace
- start · method · L23-L25 — func (t *runTrace) start(id, name, input string)
- done · method · L27-L31 — func (t *runTrace) done(id string)
- terminalText · function · L52-L136 — func terminalText(ctx context.Context, term *harness.Terminal, tr *runTrace) (string, string)
- terminalReasonLabel · function · L138-L143 — func terminalReasonLabel(reason harness.TerminalReason) string
- terminalReasonHint · function · L145-L153 — func terminalReasonHint(reason harness.TerminalReason) string
- progressSuffix · function · L155-L167 — func progressSuffix(term *harness.Terminal, tr *runTrace) string
- roundDur · function · L169-L178 — func roundDur(d time.Duration) string
