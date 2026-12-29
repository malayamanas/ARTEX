# web/src/app/(main)/function/tasks/_state/archive-overview.reducer.ts

- ArchiveOperation · type · L3-L3 — type ArchiveOperation = "restore" | "delete";
- ArchiveOverviewState · type · L5-L11 — type ArchiveOverviewState = { archive: TaskArchive | null; error: string | null; missing: boolean; pending: ArchiveOperation | null; request: number; };
- ArchiveOverviewAction · type · L13-L18 — type ArchiveOverviewAction = | { type: "requestStarted"; request: number } | { type: "requestLoaded"; request: number; archive: TaskArchive } | { type: "requestFailed"; request: number; error: string; missing: boolean } | { type: "operationStarted"; request: number; operation: ArchiveOperation } | { type: "operationFinished"; archive?: TaskArchive };
- archiveDeleteControls · function · L28-L34 — function archiveDeleteControls(state: ArchiveOverviewState)
- archiveOverviewReducer · function · L36-L62 — function archiveOverviewReducer( state: ArchiveOverviewState, action: ArchiveOverviewAction, ): ArchiveOverviewState
