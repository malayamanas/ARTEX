# server/target_health_probe.go

- targetLivenessDial · type · L30-L30 — targetLivenessDial func(ctx context.Context, host string, port int) (net.Conn, error)
- targetLivenessPinnedDial · type · L32-L32 — targetLivenessPinnedDial func(ctx context.Context, host string, port int) (net.Conn, netip.Addr, error)
- probeTargetLiveness · method · L41-L46 — func (s *Server) probeTargetLiveness(ctx context.Context, ev traffic.TargetHealthEvent) bool
- probeTargetScheme · function · L48-L62 — func probeTargetScheme(scheme string, port int) string
- probeTargetURL · function · L64-L72 — func probeTargetURL(scheme, host string, port int) string
- probeTargetLivenessDefault · method · L74-L77 — func (s *Server) probeTargetLivenessDefault(ctx context.Context, ev traffic.TargetHealthEvent) bool
- targetProbeDial · method · L82-L91 — func (s *Server) targetProbeDial(ctx context.Context, ev traffic.TargetHealthEvent) (dial targetLivenessDial, scheme string, ok bool)
- targetProbeDialPinned · method · L96-L170 — func (s *Server) targetProbeDialPinned(ctx context.Context, ev traffic.TargetHealthEvent) (dial targetLivenessPinnedDial, scheme string, ok bool)
- probeTargetGateAllowed · method · L175-L177 — func (s *Server) probeTargetGateAllowed(ctx context.Context, taskID, host string, port int, scheme string) bool
- probeTargetGateAllowedPinned · method · L179-L211 — func (s *Server) probeTargetGateAllowedPinned(ctx context.Context, taskID, host string, port int, scheme, rawURL string, pinned netip.Addr) bool
- probeTargetBlocked · method · L216-L237 — func (s *Server) probeTargetBlocked(ctx context.Context, taskID, host string, port int, pinnedHost string, pinnedPort int, scheme string) (bool, error)
- probeTargetRuleBlocked · function · L239-L264 — func probeTargetRuleBlocked(rules []db.AssetInterceptRule, host string, port int, pinnedHost, scheme string) bool
- waitProbeSpacing · function · L266-L275 — func waitProbeSpacing(ctx context.Context, d time.Duration) bool
- probeTargetLivenessWithDial · function · L277-L315 — func probeTargetLivenessWithDial(ctx context.Context, hostPort, scheme string, dial targetLivenessDial, wait func(context.Context, time.Duration) bool) bool
- probeTLS · function · L317-L320 — func probeTLS(ctx context.Context, conn net.Conn, host string) (net.Conn, error)
- probeHTTPHead · function · L322-L356 — func probeHTTPHead(ctx context.Context, host string, port int, dial targetLivenessDial, useTLS bool) int
- shouldPauseForTargetHealth · method · L362-L379 — func (s *Server) shouldPauseForTargetHealth(ctx context.Context, ev traffic.TargetHealthEvent) bool
