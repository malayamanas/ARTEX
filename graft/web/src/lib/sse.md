# web/src/lib/sse.ts

- SSEParser · class · L5-L73 — class SSEParser
- constructor · method · L12-L23 — constructor( lastEventID: string, private emit: (event: MessageEvent) => void, private cursor: (id: string) => void, private retry: (delay: number) => void, )
- feed · method · L25-L39 — feed(chunk: string): void
- consumeLine · method · L41-L72 — private consumeLine(): void
- SSEStream · class · L75-L166 — class SSEStream extends EventTarget
- constructor · method · L84-L92 — constructor( private url: string, private getToken: () => string | null, private unauthorized: () => void, )
- close · method · L94-L97 — close(): void
- event · method · L99-L105 — private event(event: Event): void
- connect · method · L107-L165 — private async connect(): Promise<void>
