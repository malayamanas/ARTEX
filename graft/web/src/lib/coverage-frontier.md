# web/src/lib/coverage-frontier.ts

- ParsedFactScope · type · L38-L41 — type ParsedFactScope = { scope: FactObservationScope | null; warning: string | null; };
- parseFactScope · function · L47-L109 — function parseFactScope(payload?: string): ParsedFactScope
- formatFactScopeChips · function · L114-L126 — function formatFactScopeChips(scope: FactObservationScope): string[]
- frontierProgressPct · function · L131-L135 — function frontierProgressPct(report: Pick<CoverageFrontierReport, "open_count" | "total_count">): number | null
- canSubmitWaiver · function · L140-L143 — function canSubmitWaiver(reason: string): boolean
- frontierCellKey · function · L148-L150 — function frontierCellKey(cell: FrontierKey): string
- isSameFrontierKey · function · L155-L163 — function isSameFrontierKey(a: FrontierKey | null | undefined, b: FrontierKey | null | undefined): boolean
- frontierWaiveKey · function · L168-L175 — function frontierWaiveKey(cell: FrontierKey): FrontierKey
