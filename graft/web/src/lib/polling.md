# web/src/lib/polling.ts

- createNonOverlappingLoader · function · L3-L13 — function createNonOverlappingLoader(load: () => Promise<void>): () => Promise<void>
- loadWithDeadline · function · L16-L45 — function loadWithDeadline<T>( load: (signal: AbortSignal) => Promise<T>, timeoutMs: number, parentSignal?: AbortSignal, ): Promise<T>
- cancel · function · L24-L27 — cancel = (reason: unknown)
- onAbort · function · L28-L28 — onAbort = ()
- setVisibleInterval · function · L50-L87 — function setVisibleInterval(callback: () => unknown | Promise<unknown>, delay: number): () => void
- visible · function · L54-L54 — visible = ()
- clear · function · L55-L58 — clear = ()
- schedule · function · L59-L62 — schedule = ()
- run · function · L63-L75 — run = async ()
- onVisibility · function · L76-L79 — onVisibility = ()
