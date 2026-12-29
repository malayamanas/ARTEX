# web/src/app/(main)/system/logs/_state/logs-page.reducer.ts

- LogsFilters · type · L16-L19 — type LogsFilters = { q: string; level: "all" | LogLine["level"]; };
- LogsPageState · type · L21-L31 — type LogsPageState = { lines: LogLine[]; filters: LogsFilters; /** Paused: incoming live lines are dropped and the view stops auto-scrolling. */ paused: boolean; /** Smallest persisted ID in the current window, or 0 for an unpersisted stream. */ beforeId: number; hasMore: boolean; historyLoaded: boolean; requests: Requests<"history">; };
- LogsPageAction · type · L33-L42 — type LogsPageAction = | RequestAction<"history"> | { type: "linesReplaced"; lines: LogLine[] } | { type: "lineReceived"; line: LogLine } | { type: "linesReceived"; lines: LogLine[] } | { type: "olderLoaded"; items: LogLine[]; hasMore: boolean } | { type: "queryChanged"; q: string } | { type: "levelChanged"; level: LogsFilters["level"] } | { type: "pauseToggled" } | { type: "cleared" };
- withLines · function · L54-L63 — function withLines(state: LogsPageState, lines: LogLine[], historyHasMore?: boolean): LogsPageState
- appendLive · function · L65-L88 — function appendLive(state: LogsPageState, incoming: LogLine[]): LogsPageState
- prependOlder · function · L91-L104 — function prependOlder(lines: LogLine[], items: LogLine[]): LogLine[]
- logsPageReducer · function · L106-L129 — function logsPageReducer(state: LogsPageState, action: LogsPageAction): LogsPageState
