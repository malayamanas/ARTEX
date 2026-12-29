# web/src/app/(main)/function/tasks/_state/concurrency-settings-dialog.reducer.ts

- ConcurrencySettingsForm · type · L10-L14 — type ConcurrencySettingsForm = { enabled: boolean; /** Raw input value; parsed and clamped on save. */ limit: string; };
- ConcurrencySettingsRequest · type · L16-L16 — type ConcurrencySettingsRequest = "load" | "save";
- ConcurrencySettingsDialogState · type · L18-L22 — type ConcurrencySettingsDialogState = { open: boolean; form: ConcurrencySettingsForm; requests: Requests<ConcurrencySettingsRequest>; };
- ConcurrencySettingsDialogAction · type · L24-L28 — type ConcurrencySettingsDialogAction = | RequestAction<ConcurrencySettingsRequest> | { type: "openChanged"; open: boolean } | { type: "formChanged"; patch: Partial<ConcurrencySettingsForm> } | { type: "settingsLoaded"; form: ConcurrencySettingsForm };
- concurrencySettingsDialogReducer · function · L36-L52 — function concurrencySettingsDialogReducer( state: ConcurrencySettingsDialogState, action: ConcurrencySettingsDialogAction, ): ConcurrencySettingsDialogState
