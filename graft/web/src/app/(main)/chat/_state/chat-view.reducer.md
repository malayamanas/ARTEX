# web/src/app/(main)/chat/_state/chat-view.reducer.ts

- ChatViewRequest · type · L12-L12 — type ChatViewRequest = "send" | "stop" | "upload";
- ChatTranscript · type · L14-L19 — type ChatTranscript = { messages: Activity[]; running: boolean; historyLoaded: boolean; hasMore: boolean; };
- ChatComposer · type · L21-L25 — type ChatComposer = { input: string; /** Already uploaded (under sessions/conv-<id>/uploads/), sent with the next message. */ attachments: ChatAttachment[]; };
- ChatViewState · type · L27-L31 — type ChatViewState = { transcript: ChatTranscript; composer: ChatComposer; requests: Requests<ChatViewRequest>; };
- ChatViewInitial · type · L33-L33 — type ChatViewInitial = { input?: string; attachments?: ChatAttachment[] } | undefined;
- ChatViewAction · type · L35-L49 — type ChatViewAction = | RequestAction<ChatViewRequest> // transcript | { type: "conversationReset" } | { type: "latestHistoryLoaded"; items: Activity[]; hasMore: boolean; running: boolean } | { type: "latestHistoryFailed" } | { type: "olderHistoryMerged"; items: Activity[]; hasMore: boolean } | { type: "messagesPolled"; items: Activity[]; running: boolean } | { type: "transcriptChanged"; patch: Partial<ChatTranscript> } // composer | { type: "composerChanged"; patch: Partial<ChatComposer> } | { type: "attachmentsUploaded"; attachments: ChatAttachment[] } | { type: "attachmentRemoved"; path: string } | { type: "messageSendStarted" } | { type: "messageSendFailed"; input: string; attachments: ChatAttachment[] };
- initChatViewState · function · L51-L57 — function initChatViewState(initial: ChatViewInitial): ChatViewState
- patchTranscript · function · L59-L61 — function patchTranscript(state: ChatViewState, patch: Partial<ChatTranscript>): ChatViewState
- chatViewReducer · function · L63-L129 — function chatViewReducer(state: ChatViewState, action: ChatViewAction): ChatViewState
