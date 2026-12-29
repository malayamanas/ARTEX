# web/src/lib/tamper-hooks.ts

- ParsedRawResponse · interface · L28-L34 — interface ParsedRawResponse
- emptyHeaders · function · L38-L40 — function emptyHeaders(): Record<string, string[]>
- parseRawResponse · function · L42-L72 — function parseRawResponse(raw: string): ParsedRawResponse
- ExchangeDryRunConversion · interface · L74-L80 — interface ExchangeDryRunConversion
- exchangeDetailToDryRunIO · function · L82-L132 — function exchangeDetailToDryRunIO( detail: { req: string; resp: string }, fallbackUrl?: string, ): ExchangeDryRunConversion
- parseHeaderLines · function · L134-L148 — function parseHeaderLines(text: string): Record<string, string[]>
- formatHeaderLines · function · L150-L160 — function formatHeaderLines(headers?: Record<string, string[]> | null): string
- parseHeaderMatcherLines · function · L162-L178 — function parseHeaderMatcherLines(text: string): TamperHookHeaderMatcher[]
- formatHeaderMatcherLines · function · L180-L183 — function formatHeaderMatcherLines(matchers?: TamperHookHeaderMatcher[]): string
- parseCsvList · function · L185-L190 — function parseCsvList(text: string, upper = false): string[]
- buildMatchers · function · L192-L219 — function buildMatchers(fields: { methods: string; host: string; urlRegex: string; headers: string; bodyRegex: string; status: string; respHeaders: string; respBodyRegex: string; phase: "request" | "response"; }): TamperHookMatchers
- decodeTraceAfter · function · L222-L235 — function decodeTraceAfter(after: string | null | undefined): string | null
- isTraceLineMasked · function · L240-L244 — function isTraceLineMasked(line: TamperTraceLine): boolean
- isHmac · function · L241-L241 — isHmac = (h: string)
