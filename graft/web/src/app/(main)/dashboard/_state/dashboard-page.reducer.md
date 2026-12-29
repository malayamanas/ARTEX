# web/src/app/(main)/dashboard/_state/dashboard-page.reducer.ts

- TokenVersion · type · L20-L20 — type TokenVersion = "old" | "new";
- TokenTab · type · L22-L22 — type TokenTab = number | null | "all";
- TokenDays · type · L23-L23 — type TokenDays = 7 | 30 | 90 | 180 | 365;
- DashboardLive · type · L26-L34 — type DashboardLive = { findings: Finding[]; stats: Stats | null; settings: Settings | null; pending: InterceptPending[]; activity: Activity[]; tokens: TokenTotal | null; convTokens: ConvTokenSummary[]; };
- DashboardSystem · type · L37-L46 — type DashboardSystem = { traffic: TrafficExchange[]; assetCounts: Record<string, number>; agents: Agent[]; mcpServers: MCPServer[]; skills: SkillItem[]; tools: Tool[]; llmProfiles: LLMProfile[]; usageStats: UsageStats | null; };
- TokenView · type · L48-L53 — type TokenView = { /** Data source: old = activity (task.tokens + conversations), new = the llm_usage metering ledger. */ version: TokenVersion; tab: TokenTab; days: TokenDays; };
- DashboardPageState · type · L55-L61 — type DashboardPageState = { /** Polled on its own: the task list is the most expensive source. */ tasks: Task[]; live: DashboardLive; system: DashboardSystem; tokenView: TokenView; };
- DashboardPageAction · type · L63-L67 — type DashboardPageAction = | { type: "tasksLoaded"; tasks: Task[] } | { type: "liveLoaded"; live: DashboardLive } | { type: "systemLoaded"; system: DashboardSystem } | { type: "tokenViewChanged"; patch: Partial<TokenView> };
- dashboardPageReducer · function · L93-L111 — function dashboardPageReducer(state: DashboardPageState, action: DashboardPageAction): DashboardPageState
