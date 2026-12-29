# server/traffic_ingest.go

- ingestTraffic · method · L29-L69 — func (s *Server) ingestTraffic(w http.ResponseWriter, r *http.Request)
- rejectIngestedExchange · function · L75-L91 — func rejectIngestedExchange(e traffic.ExternalExchange, panelHost, panelPort string, panelExplicitPort bool, callerTokens []string) bool
- splitPanelHostPort · function · L93-L113 — func splitPanelHostPort(rawHost string, isTLS bool) (host, port string, explicitPort bool)
- normalizeIngestPort · function · L115-L124 — func normalizeIngestPort(p string) string
- normalizeIngestHost · function · L126-L128 — func normalizeIngestHost(h string) string
- isLoopbackIngestHost · function · L130-L138 — func isLoopbackIngestHost(host string) bool
- isPanelOriginURL · function · L140-L158 — func isPanelOriginURL(u *url.URL, scheme, panelHost, panelPort string, panelExplicitPort bool) bool
- extractCallerSessionTokens · function · L163-L169 — func extractCallerSessionTokens(r *http.Request) []string
- extractIngestBearerToken · function · L171-L177 — func extractIngestBearerToken(v string) string
- constantTimeTokenMatch · function · L179-L190 — func constantTimeTokenMatch(candidate string, tokens []string) bool
- headersCarrySessionToken · function · L192-L219 — func headersCarrySessionToken(headers map[string]string, tokens []string) bool
- exchangeCarriesSessionToken · function · L221-L223 — func exchangeCarriesSessionToken(e traffic.ExternalExchange, tokens []string) bool
- truncateBody · function · L225-L234 — func truncateBody(s string) string
