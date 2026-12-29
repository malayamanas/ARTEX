# web/src/app/(main)/function/browser/_state/shared-browser-page.reducer.ts

- AddressBar · type · L12-L15 — type AddressBar = { value: string; editing: boolean; };
- SharedBrowserPageState · type · L17-L24 — type SharedBrowserPageState = { status: SharedBrowserStatus; frame: string; connected: boolean; address: AddressBar; /** `control` covers start/stop/navigation actions; load and input errors land on it too. */ requests: Requests<"control">; };
- SharedBrowserPageAction · type · L26-L31 — type SharedBrowserPageAction = | RequestAction<"control"> | { type: "statusChanged"; status: SharedBrowserStatus } | { type: "frameReceived"; frame: string } | { type: "connectionChanged"; connected: boolean } | { type: "addressChanged"; patch: Partial<AddressBar> };
- initSharedBrowserPageState · function · L34-L42 — function initSharedBrowserPageState(status: SharedBrowserStatus): SharedBrowserPageState
- sharedBrowserPageReducer · function · L44-L59 — function sharedBrowserPageReducer( state: SharedBrowserPageState, action: SharedBrowserPageAction, ): SharedBrowserPageState
