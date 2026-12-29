# web/src/components/scope-text-editor.tsx

- ScopeTextEditor · function · L20-L81 — function ScopeTextEditor({ id, value, onValueChange, parsed, label = t("Asset scope"), description = t("One per line; domains, IPs, CIDRs, ICP filings, and company keywords are recognized automatically."), }: { id: string; value: string; onValueChange: (value: string) => void; parsed: ParsedCompanyScopeText; label?: string; description?: string; })
