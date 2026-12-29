# web/src/app/(main)/system/notify/_state/notify-page.reducer.ts

- ChannelEditor · type · L5-L10 — type ChannelEditor = { open: boolean; /** Channel being edited; null = adding a new one. */ editing: NotificationChannel | null; form: ChannelForm; };
- GlobalSettings · type · L12-L18 — type GlobalSettings = { baseURL: string; digestMin: string; /** Message render limits; only exposed through /api/settings. */ summaryMax: string; assetsMax: string; };
- NotificationSettings · type · L20-L23 — type NotificationSettings = Pick< Settings, "notify_public_base_url" | "notify_digest_interval_min" | "notify_summary_max_runes" | "notify_assets_max_shown" >;
- NotifyPageState · type · L25-L29 — type NotifyPageState = { editor: ChannelEditor; globals: GlobalSettings; globalLoad: "loading" | "ready" | "failed"; };
- NotifyPageAction · type · L31-L41 — type NotifyPageAction = | { type: "newChannelOpened"; form: ChannelForm } | { type: "editChannelOpened"; channel: NotificationChannel } | { type: "editorOpenChanged"; open: boolean } | { type: "formFieldChanged"; patch: Partial<ChannelForm> } | { type: "formConfigChanged"; key: string; value: unknown } | { type: "globalsChanged"; patch: Partial<GlobalSettings> } | { type: "globalsLoaded"; meta: NotificationMeta; settings: NotificationSettings } | { type: "globalsLoadFailed" } | { type: "globalsRetried" } | { type: "globalsSaved"; settings: NotificationSettings };
- initNotifyPageState · function · L44-L50 — function initNotifyPageState(form: ChannelForm): NotifyPageState
- formFromChannel · function · L52-L71 — function formFromChannel(ch: NotificationChannel): ChannelForm
- notifyPageReducer · function · L73-L123 — function notifyPageReducer(state: NotifyPageState, action: NotifyPageAction): NotifyPageState
