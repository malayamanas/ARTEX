# web/src/app/(main)/system/chat-bridge/_state/chat-bridge-page.reducer.ts

- ChatBridgeForm · interface · L4-L14 — interface ChatBridgeForm
- formFrom · function · L16-L25 — function formFrom(b: ChatBridge | undefined): ChatBridgeForm
- ChatBridgePageState · type · L27-L30 — type ChatBridgePageState = { form: ChatBridgeForm; loaded: boolean; };
- ChatBridgePageAction · type · L32-L34 — type ChatBridgePageAction = | { type: "formReset"; bridge: ChatBridge | undefined } | { type: "formChanged"; patch: Partial<ChatBridgeForm> };
- chatBridgePageReducer · function · L41-L48 — function chatBridgePageReducer(state: ChatBridgePageState, action: ChatBridgePageAction): ChatBridgePageState
