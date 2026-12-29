# web/src/lib/status.ts

- Tone · type · L6-L6 — type Tone = "neutral" | "blue" | "green" | "amber" | "red" | "rose" | "violet" | "slate";
- StatusMeta · interface · L31-L34 — interface StatusMeta
- StatusDomain · type · L134-L134 — type StatusDomain = keyof typeof maps;
- statusMeta · function · L136-L138 — function statusMeta(domain: StatusDomain, key: string): StatusMeta
- httpStatusTone · function · L141-L147 — function httpStatusTone(code: number): string
