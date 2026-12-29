# web/src/app/(main)/function/commands/_state/commands-page.reducer.ts

- CommandsFilters · type · L15-L22 — type CommandsFilters = { /** Raw search box value, updated on every keystroke. */ query: string; /** Trimmed, debounced query actually sent to the API. */ debouncedQuery: string; /** Task ID filter, digits only. */ task: string; };
- CommandsStats · type · L25-L29 — type CommandsStats = { open: boolean; items: ToolStat[]; loading: boolean; };
- CommandsPageState · type · L31-L38 — type CommandsPageState = { filters: CommandsFilters; pagination: Pagination; list: ListState<CommandRecord>; stats: CommandsStats; /** Execution shown in the detail sheet. */ selected: CommandRecord | null; };
- CommandsPageAction · type · L40-L50 — type CommandsPageAction = | PaginationAction | ListAction<CommandRecord> | { type: "queryChanged"; query: string } | { type: "queryDebounced" } | { type: "taskFilterChanged"; task: string } | { type: "statsOpenChanged"; open: boolean } | { type: "statsLoadStarted" } | { type: "statsLoaded"; items: ToolStat[] } | { type: "statsLoadFinished" } | { type: "selected"; command: CommandRecord | null };
- commandsPageReducer · function · L60-L89 — function commandsPageReducer(state: CommandsPageState, action: CommandsPageAction): CommandsPageState
