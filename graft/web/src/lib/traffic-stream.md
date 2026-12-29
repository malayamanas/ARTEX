# web/src/lib/traffic-stream.ts

- TrafficStreamState · interface · L3-L10 — interface TrafficStreamState
- emptyTrafficStreamState · function · L12-L14 — function emptyTrafficStreamState(): TrafficStreamState
- FetchPage · type · L16-L21 — type FetchPage = ( id: string, offset: number, limit: number, direction: TrafficStreamDirection, ) => Promise<TrafficStreamPage>;
- createTrafficStreamPager · function · L25-L78 — function createTrafficStreamPager(fetchPage: FetchPage, onChange: (state: TrafficStreamState) => void)
- update · function · L31-L34 — function update(patch: Partial<TrafficStreamState>)
- load · function · L36-L58 — async function load(offset: number)
- select · method · L61-L65 — select(id: string, nextDirection: TrafficStreamDirection)
- refresh · method · L66-L68 — refresh()
- loadMore · method · L69-L73 — loadMore()
- cancel · method · L74-L76 — cancel()
