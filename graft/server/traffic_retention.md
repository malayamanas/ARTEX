# server/traffic_retention.go

- trafficRetentionDays · function · L25-L35 — func trafficRetentionDays(pg *db.DB) int
- trafficRetentionCutoff · function · L37-L39 — func trafficRetentionCutoff(days int, now time.Time) int64
- sweepTrafficRetention · method · L43-L66 — func (s *Server) sweepTrafficRetention(now time.Time)
- runTrafficRetention · method · L70-L85 — func (s *Server) runTrafficRetention(ctx context.Context)
- pruneTrafficRetention · method · L89-L112 — func (s *Server) pruneTrafficRetention(w http.ResponseWriter, r *http.Request)
