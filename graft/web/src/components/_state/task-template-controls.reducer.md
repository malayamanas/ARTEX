# web/src/components/_state/task-template-controls.reducer.ts

- TemplatePicker · type · L6-L9 — type TemplatePicker = { inputValue: string; pending: TaskTemplate | null; };
- TemplateManagerDialog · type · L11-L14 — type TemplateManagerDialog = { open: boolean; seed: TemplateSeed | null; };
- TaskTemplateControlsState · type · L16-L20 — type TaskTemplateControlsState = { templates: ListState<TaskTemplate>; picker: TemplatePicker; manager: TemplateManagerDialog; };
- TaskTemplateControlsAction · type · L22-L33 — type TaskTemplateControlsAction = | ListAction<TaskTemplate> | { type: "inputValueChanged"; value: string } | { type: "confirmRequested"; template: TaskTemplate } | { type: "confirmClosed" } /** Confirmation dismissed: the combobox text returns to the selected template. */ | { type: "confirmDismissed"; inputValue: string } | { type: "managerOpened"; seed: TemplateSeed | null } | { type: "managerOpenChanged"; open: boolean } /** Created or updated: moves the template to the top of the list. */ | { type: "templateUpserted"; template: TaskTemplate } | { type: "templateRemoved"; id: number };
- withItems · function · L41-L43 — function withItems(state: TaskTemplateControlsState, items: TaskTemplate[]): TaskTemplateControlsState
- taskTemplateControlsReducer · function · L45-L77 — function taskTemplateControlsReducer( state: TaskTemplateControlsState, action: TaskTemplateControlsAction, ): TaskTemplateControlsState
