# web/src/app/(main)/function/traffic/_components/replay-panel.tsx

- HeaderRow · type · L21-L21 — type HeaderRow = TrafficReplayHeader & { key: number };
- ReplayForm · type · L23-L33 — type ReplayForm = { method: string; url: string; rows: HeaderRow[]; body: string; applyRules: boolean; // Headers of the recorded request that the server would not send. dropped: string[]; binary: boolean; bodyPreviewOnly: boolean; };
- toRows · function · L36-L36 — toRows = (headers: TrafficReplayHeader[]): HeaderRow[]
- initialForm · function · L38-L51 — function initialForm(exchange: TrafficExchange, raw: string): ReplayForm
- describeError · function · L62-L66 — function describeError(e: unknown): { title: string; message: string }
- ReplayPanel · function · L70-L300 — function ReplayPanel({ exchange, raw, methods, onRecorded, }: { exchange: TrafficExchange; // The recorded request, with Host filled in. raw: string; methods: string[]; // Called when the replayed exchange was recorded, so the list can refetch. onRecorded: () => void; })
- update · function · L100-L100 — update = (patch: Partial<ReplayForm>)
- updateRow · function · L101-L102 — updateRow = (key: number, patch: Partial<TrafficReplayHeader>)
- send · function · L107-L132 — send = ()
