# web/src/app/(main)/function/traffic/_components/stream-messages.tsx

- fmtDirection · function · L19-L23 — function fmtDirection(direction: string)
- hexDump · function · L26-L33 — function hexDump(bytes: Uint8Array)
- FullPayload · type · L35-L35 — type FullPayload = { loading: boolean; text?: string; error?: string };
- StreamMessageRow · function · L40-L99 — function StreamMessageRow({ message }: { message: TrafficStreamMessage })
- loadFull · function · L44-L56 — loadFull = ()
- StreamMessagesProps · type · L103-L103 — type StreamMessagesProps = { exchangeId: string; kind: "websocket" | "sse" };
- StreamMessagesPanel · function · L105-L108 — function StreamMessagesPanel(props: StreamMessagesProps)
- StreamMessages · function · L110-L198 — function StreamMessages({ exchangeId, kind }: StreamMessagesProps)
- renderBody · function · L161-L197 — function renderBody()
