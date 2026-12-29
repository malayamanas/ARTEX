# web/src/app/(main)/function/sync/_state/sync-workbench.reducer.ts

- Dimension · type · L21-L21 — type Dimension = "project" | "task";
- SyncResultData · type · L23-L23 — type SyncResultData = Awaited<ReturnType<typeof api.ssSync>>;
- SyncBrowse · type · L29-L32 — type SyncBrowse = { dimension: Dimension; search: string; };
- SyncList · type · L36-L40 — type SyncList = { projects: SSProject[]; tasks: SSTask[]; loading: boolean; };
- SyncOptions · type · L43-L46 — type SyncOptions = { assetTypes: Record<string, boolean>; createCompany: boolean; };
- SyncWorkbenchState · type · L48-L59 — type SyncWorkbenchState = { browse: SyncBrowse; /** One-based pages. */ pagination: Pagination; list: SyncList; /** Selected project IDs or task names. */ selection: Set<string>; options: SyncOptions; /** Last sync result; cleared when a new sync starts. */ syncResult: SyncResultData | null; requests: Requests<"sync">; };
- SyncWorkbenchAction · type · L61-L78 — type SyncWorkbenchAction = | PaginationAction | SelectionAction<string> | RequestAction<"sync"> | { type: "dimensionChanged"; dimension: Dimension } | { type: "searchChanged"; search: string } | { type: "searchSubmitted" } /** Previous / next relative to the current page (the slice keeps it at or above page 1). */ | { type: "pageStepped"; delta: number } | { type: "listLoadStarted" } | { type: "projectsLoaded"; projects: SSProject[] } | { type: "tasksLoaded"; tasks: SSTask[] } | { type: "listLoadFinished" } | { type: "allRowsToggled"; ids: string[] } | { type: "assetTypeToggled"; key: string; checked: boolean } | { type: "createCompanyChanged"; checked: boolean } | { type: "syncStarted" } | { type: "syncSucceeded"; result: SyncResultData };
- syncWorkbenchReducer · function · L90-L151 — function syncWorkbenchReducer(state: SyncWorkbenchState, action: SyncWorkbenchAction): SyncWorkbenchState
