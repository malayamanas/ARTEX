# web/src/app/(main)/system/notify/_components/channel-fields.ts

- FieldKind · type · L29-L29 — type FieldKind = "text" | "password" | "number" | "select" | "textarea" | "switch" | "kv" | "list";
- FieldDef · interface · L30-L37 — interface FieldDef
- ChannelForm · type · L191-L204 — type ChannelForm = { name: string; kind: string; mode: "realtime" | "digest"; enabled: boolean; ratePerMin: string; config: Record<string, unknown>; minSeverity: string; includeText: string; excludeText: string; taskIDsText: string; assetIDsText: string; onStatusChange: boolean; };
- emptyForm · function · L206-L219 — emptyForm = (kind: string): ChannelForm
- parseKV · function · L222-L233 — function parseKV(text: string): { headers: Record<string, string> } | { invalidLine: number }
- parseIDs · function · L236-L240 — function parseIDs(text: string): number[] | null
- parseKeywords · function · L242-L247 — function parseKeywords(text: string): string[]
