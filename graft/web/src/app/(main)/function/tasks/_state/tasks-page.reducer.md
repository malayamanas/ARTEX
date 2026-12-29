# web/src/app/(main)/function/tasks/_state/tasks-page.reducer.ts

- TaskStatusFilter · type · L19-L19 — type TaskStatusFilter = TaskStatus | "all";
- TasksFilters · type · L21-L28 — type TasksFilters = { query: string; status: TaskStatusFilter; /** "all", the uncategorized sentinel, or a category ID as a string. */ category: string; /** Set once the saved status/category filters were read from localStorage. */ hydrated: boolean; };
- TasksCategories · type · L30-L33 — type TasksCategories = { items: TaskCategory[]; loaded: boolean; };
- TasksBulkRequest · type · L35-L35 — type TasksBulkRequest = "pause" | "resume" | "moveCategory";
- TasksPageState · type · L37-L48 — type TasksPageState = { tasks: Task[]; categories: TasksCategories; filters: TasksFilters; /** One-based, client-side pager over the filtered list. */ pagination: Pagination; /** Unix seconds, ticked every second while a task is running. */ nowSec: number; /** Multi-select survives paging/filter changes and only shrinks when a task disappears. */ selectedIds: Set<string>; bulk: Requests<TasksBulkRequest>; };
- TasksPageAction · type · L50-L62 — type TasksPageAction = | PaginationAction | SelectionAction<string> | RequestAction<TasksBulkRequest> | { type: "tasksLoaded"; tasks: Task[] } | { type: "taskCategoryMoved"; taskID: string; category: TaskCategory | null } | { type: "categoriesLoaded"; categories: TaskCategory[] } | { type: "filtersChanged"; patch: Partial<TasksFilters> } | { type: "filtersHydrated"; status?: TaskStatusFilter; category?: string } | { type: "clockTicked"; nowSec: number } | { type: "taskSelectionToggled"; id: string; checked: boolean } | { type: "pageSelectionToggled"; ids: string[]; checked: boolean } | { type: "tasksDeselected"; ids: string[] };
- initTasksPageState · function · L64-L74 — function initTasksPageState(nowSec: number): TasksPageState
- bulkControlling · function · L76-L80 — function bulkControlling(bulk: Requests<TasksBulkRequest>): "pause" | "resume" | null
- moveTaskCategory · function · L82-L86 — function moveTaskCategory(tasks: Task[], taskID: string, category: TaskCategory | null): Task[]
- withSelection · function · L88-L90 — function withSelection(state: TasksPageState, action: SelectionAction<string>): TasksPageState
- withTasks · function · L92-L94 — function withTasks(state: TasksPageState, tasks: Task[]): TasksPageState
- tasksPageReducer · function · L96-L129 — function tasksPageReducer(state: TasksPageState, action: TasksPageAction): TasksPageState
