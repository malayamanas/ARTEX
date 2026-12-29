# web/src/lib/company-scope.ts

- CompanyScopeTextIssue · type · L6-L10 — type CompanyScopeTextIssue = { line: number; rule?: CompanyScopeRule; error?: string; };
- ParsedCompanyScopeText · type · L12-L15 — type ParsedCompanyScopeText = { rules: CompanyScopeRule[]; errors: Array<{ line: number; error: string }>; };
- isCompanyScopeKind · function · L19-L21 — function isCompanyScopeKind(value: unknown): value is CompanyScopeKind
- isIPv4 · function · L23-L28 — function isIPv4(value: string): boolean
- isIPv6 · function · L30-L53 — function isIPv6(value: string): boolean
- countSegments · function · L34-L48 — countSegments = (half: string): number | null
- ipVersion · function · L55-L59 — function ipVersion(value: string): 4 | 6 | null
- looksLikeIPAddress · function · L61-L79 — function looksLikeIPAddress(value: string): boolean
- domainHostname · function · L81-L100 — function domainHostname(value: string): string | null
- companyScopeRuleError · function · L102-L137 — function companyScopeRuleError(rule: CompanyScopeRule): string
- classifyCompanyScopeLine · function · L139-L176 — function classifyCompanyScopeLine( raw: string, line: number, preservedRule?: CompanyScopeRule, ): CompanyScopeTextIssue
- parseCompanyScopeText · function · L178-L201 — function parseCompanyScopeText( value: string, options: { preservedRules?: CompanyScopeRule[] } = {}, ): ParsedCompanyScopeText
- normalizeCompanyScopeValue · function · L203-L209 — function normalizeCompanyScopeValue(rule: CompanyScopeRule): string
