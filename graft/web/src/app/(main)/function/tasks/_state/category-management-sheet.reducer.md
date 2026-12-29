# web/src/app/(main)/function/tasks/_state/category-management-sheet.reducer.ts

- CategoryManagementView · type · L10-L10 — type CategoryManagementView = number | "uncategorized" | "new";
- CategoryEditor · type · L12-L15 — type CategoryEditor = { view: CategoryManagementView; draftName: string; };
- CategoryTaskDrag · type · L17-L21 — type CategoryTaskDrag = { /** Task whose category update request is in flight (a per-task ID, so not a `request` slice). */ movingTaskID: string | null; activeTaskID: string | null; };
- CategoryManagementRequest · type · L23-L23 — type CategoryManagementRequest = "save" | "delete";
- CategoryManagementSheetState · type · L25-L31 — type CategoryManagementSheetState = { open: boolean; editor: CategoryEditor; deleteDialogOpen: boolean; requests: Requests<CategoryManagementRequest>; drag: CategoryTaskDrag; };
- CategoryManagementSheetAction · type · L33-L39 — type CategoryManagementSheetAction = | RequestAction<CategoryManagementRequest> | { type: "openChanged"; open: boolean } | { type: "viewSelected"; view: CategoryManagementView; draftName: string } | { type: "draftNameChanged"; draftName: string } | { type: "deleteDialogOpenChanged"; open: boolean } | { type: "dragChanged"; patch: Partial<CategoryTaskDrag> };
- categoryManagementSheetReducer · function · L49-L70 — function categoryManagementSheetReducer( state: CategoryManagementSheetState, action: CategoryManagementSheetAction, ): CategoryManagementSheetState
