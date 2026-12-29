# agent/mainagent.go

- MainAgent · struct · L21-L37 — MainAgent
- SetNoaEnabled · method · L42-L42 — func (m *MainAgent) SetNoaEnabled(fn func() bool)
- SetNonStreaming · method · L46-L46 — func (m *MainAgent) SetNonStreaming(fn func() bool)
- nonStreaming · method · L48-L48 — func (m *MainAgent) nonStreaming() bool
- SetMaxTokens · method · L52-L52 — func (m *MainAgent) SetMaxTokens(fn func() int)
- maxTokens · method · L54-L59 — func (m *MainAgent) maxTokens() int
- NewMainAgent · function · L61-L63 — func NewMainAgent(prov llm.Provider, model, workDir string, tx *transcript.Store, window, maxTurns int) *MainAgent
- SetCompactionWindowResolver · method · L65-L65 — func (m *MainAgent) SetCompactionWindowResolver(fn func() int)
- compactionWindow · method · L67-L72 — func (m *MainAgent) compactionWindow() int
- SetProxy · method · L76-L76 — func (m *MainAgent) SetProxy(addr, caCert string)
- SetFactTraffic · method · L79-L79 — func (m *MainAgent) SetFactTraffic(FactTrafficLookup)
- SetWebSearch · method · L82-L82 — func (m *MainAgent) SetWebSearch(o WebSearchOpts)
- SetSteerWork · method · L86-L86 — func (m *MainAgent) SetSteerWork(fn func(intentID int64, msg string) error)
- mainAgentSystem · function · L106-L109 — func mainAgentSystem(goal, dataDir, _ string) string
- Chat · method · L116-L209 — func (m *MainAgent) Chat(ctx context.Context, taskID int64, mainSeg int, as *db.AssetStore, ts *db.ExplorationStore, goal, message string, hooks harness.HookRunner, emit func(db.Activity), notify, resume func(), notifyGoal func([]string), notifyHint func(string, []string)) (string, error)
