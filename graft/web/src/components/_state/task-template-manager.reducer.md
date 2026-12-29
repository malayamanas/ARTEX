# web/src/components/_state/task-template-manager.reducer.ts

- TemplateDraft · type · L11-L17 — type TemplateDraft = { name: string; description: string; goal: string; categoryID: number | null; interceptRules: AssetInterceptRuleInput[]; };
- TemplateSeed · type · L20-L20 — type TemplateSeed = Pick<TemplateDraft, "description" | "goal" | "categoryID" | "interceptRules">;
- TemplateRequest · type · L22-L22 — type TemplateRequest = "save" | "delete";
- TemplateEditor · type · L25-L28 — type TemplateEditor = { selectedID: number | null; draft: TemplateDraft; };
- TaskTemplateManagerState · type · L30-L36 — type TaskTemplateManagerState = { editor: TemplateEditor; categories: TaskCategory[]; deleteOpen: boolean; /** Errors are toasted; only `pending` is used. */ requests: Requests<TemplateRequest>; };
- TaskTemplateManagerAction · type · L38-L49 — type TaskTemplateManagerAction = | RequestAction<TemplateRequest> | { type: "managerOpened"; seed: TemplateSeed | null; templates: TaskTemplate[] } | { type: "templateSelected"; template: TaskTemplate } | { type: "newStarted" } | { type: "draftChanged"; patch: Partial<TemplateDraft> } | { type: "templateCreated"; template: TaskTemplate; submitted: TemplateEditor } | { type: "templateUpdated"; template: TaskTemplate; submitted: TemplateEditor } /** `templates` is the list from before the deletion. */ | { type: "templateDeleted"; id: number; templates: TaskTemplate[] } | { type: "categoriesLoaded"; categories: TaskCategory[] } | { type: "deleteOpenChanged"; open: boolean };
- emptyDraft · function · L51-L57 — emptyDraft = (): TemplateDraft
- templateDraft · function · L59-L67 — function templateDraft(template: TaskTemplate): TemplateDraft
- edit · function · L76-L83 — function edit(state: TaskTemplateManagerState, template: TaskTemplate | null): TaskTemplateManagerState
- taskTemplateManagerReducer · function · L85-L121 — function taskTemplateManagerReducer( state: TaskTemplateManagerState, action: TaskTemplateManagerAction, ): TaskTemplateManagerState
