# web/src/lib/chat-send-mode.ts

- ChatSendMode · type · L11-L11 — type ChatSendMode = "enter" | "ctrl-enter";
- parseMode · function · L21-L23 — function parseMode(raw: string | null): ChatSendMode
- subscribe · function · L29-L36 — function subscribe(listener: () => void)
- getSnapshot · function · L39-L41 — function getSnapshot(): ChatSendMode
- getServerSnapshot · function · L44-L46 — function getServerSnapshot(): ChatSendMode
- useChatSendMode · function · L48-L50 — function useChatSendMode(): ChatSendMode
- setChatSendMode · function · L52-L55 — function setChatSendMode(mode: ChatSendMode)
- shouldSubmitOnKey · function · L61-L66 — function shouldSubmitOnKey(e: React.KeyboardEvent, mode: ChatSendMode): boolean
