# web/src/app/(main)/function/tasks/detail/_state/retests-tab.reducer.ts

- RetestsList · type · L13-L17 — type RetestsList = { /** Last loaded page; may belong to a different page number while the next one loads. */ data: FindingsPage | null; error: string; };
- RetestsTabState · type · L19-L27 — type RetestsTabState = { /** One-based pages of PAGE_SIZE findings. */ pagination: Pagination; list: RetestsList; /** Finding whose retest panel is shown. */ selectedId: string; /** Bumped to reload immediately (retry, retest completed). */ refreshVersion: number; };
- RetestsTabAction · type · L29-L34 — type RetestsTabAction = | PaginationAction | { type: "pageLoaded"; data: FindingsPage } | { type: "loadFailed"; error: string } | { type: "findingSelected"; id: string } | { type: "refreshRequested" };
- retestsTabReducer · function · L43-L60 — function retestsTabReducer(state: RetestsTabState, action: RetestsTabAction): RetestsTabState
