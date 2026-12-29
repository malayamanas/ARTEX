# web/src/components/_state/link-traffic-dialog.reducer.ts

- LinkTrafficState · type · L15-L23 — type LinkTrafficState = { query: string; /** 1-based, as the findings API expects. */ pagination: Pagination; list: ListState<Finding>; selected: Finding | null; saving: boolean; error: string; };
- LinkTrafficAction · type · L25-L33 — type LinkTrafficAction = | PaginationAction | ListAction<Finding> | { type: "queryChanged"; query: string } | { type: "findingSelected"; finding: Finding } | { type: "loadFailed"; error: string } | { type: "saveStarted" } | { type: "saveFailed"; error: string } | { type: "saveFinished" };
- linkTrafficReducer · function · L44-L69 — function linkTrafficReducer(state: LinkTrafficState, action: LinkTrafficAction): LinkTrafficState
