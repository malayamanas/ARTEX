# server/dnslog_oob.go

- dnslogPollInterval · function · L29-L46 — func dnslogPollInterval() (time.Duration, bool)
- startDNSLogWatcher · method · L52-L72 — func (s *Server) startDNSLogWatcher()
- dnslogTaskActive · method · L74-L91 — func (s *Server) dnslogTaskActive(t *Task) bool
- dnslogHandleMatchesTask · function · L93-L105 — func dnslogHandleMatchesTask(task *Task, handle dnslogSessionHandle) (int64, bool)
- pollDNSLogOnce · method · L110-L164 — func (s *Server) pollDNSLogOnce(ctx context.Context) int
- pollTarget · struct · L118-L121 — pollTarget
- dnslogParsedEvent · struct · L166-L174 — dnslogParsedEvent
- stripNUL · function · L176-L178 — func stripNUL(s string) string
- parseDNSLogEvent · function · L180-L202 — func parseDNSLogEvent(raw json.RawMessage) dnslogParsedEvent
- dnslogInteractionDedupeKey · function · L204-L211 — func dnslogInteractionDedupeKey(raw json.RawMessage) string
- formatDNSLogAttribution · function · L213-L232 — func formatDNSLogAttribution(handle dnslogSessionHandle) string
- recordDNSLogOOBHits · method · L234-L400 — func (s *Server) recordDNSLogOOBHits(ctx context.Context, task *Task, handle dnslogSessionHandle, events []json.RawMessage) bool
