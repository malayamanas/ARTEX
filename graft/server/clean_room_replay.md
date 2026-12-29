# server/clean_room_replay.go

- replayExchange · struct · L67-L72 — replayExchange
- replayReply · struct · L75-L80 — replayReply
- replayCleanRoom · method · L85-L108 — func (s *Server) replayCleanRoom(ctx context.Context, cancel context.CancelCauseFunc, retest *db.FindingRetest, conv *db.Conversation, busyKey string) bool
- runCleanRoomReplay · method · L113-L158 — func (s *Server) runCleanRoomReplay(ctx context.Context, retestID, conversationID int64) ([]string, []replayReply, error)
- replayExchanges · method · L164-L196 — func (s *Server) replayExchanges(f *db.DBFinding, bindings []db.FindingTrafficBinding) (baselines, proofs []replayExchange, err error)
- newReplayExchange · function · L200-L276 — func newReplayExchange(b db.FindingTrafficBinding) (replayExchange, error)
- replayActs · function · L280-L298 — func replayActs(v traffic.RequestValue) bool
- impact · method · L301-L304 — func (x replayExchange) impact(id string, answer traffic.AccessAnswer) agent.ImpactExchange
- replayHead · function · L308-L318 — func replayHead(head string) (first string, headers []traffic.HARHeader, ok bool)
- recordedAnswer · method · L320-L333 — func (s *Server) recordedAnswer(snap db.TrafficEvidenceSnapshot) (traffic.AccessAnswer, error)
- replayAllowed · method · L341-L412 — func (s *Server) replayAllowed(ctx context.Context, tid int64, x replayExchange, pinned netip.Addr) error
- endpoint · method · L414-L418 — func (x replayExchange) endpoint() (string, int)
- sendReplay · method · L422-L485 — func (s *Server) sendReplay(ctx context.Context, tid int64, owner string, x replayExchange) (replayReply, error)
- read · method · L489-L510 — func (r *replayReply) read(res wire.RawHTTPResult) error
- judgeReplay · function · L514-L542 — func judgeReplay(f *db.DBFinding, quotes []string, replies []replayReply) error
- settleReplayedCleanRoom · method · L548-L580 — func (s *Server) settleReplayedCleanRoom(ctx context.Context, retest *db.FindingRetest, conv *db.Conversation, quotes []string, replies []replayReply) bool
- replayEvidence · function · L584-L604 — func replayEvidence(quotes []string, replies []replayReply) (evidence, control string)
