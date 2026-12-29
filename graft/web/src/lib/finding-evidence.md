# web/src/lib/finding-evidence.ts

- EvidenceValue · type · L1-L1 — type EvidenceValue = string | number | boolean | null | EvidenceValue[] | { [key: string]: EvidenceValue };
- ParsedEvidence · type · L3-L7 — type ParsedEvidence = { author?: string; content?: EvidenceValue; fields: [string, EvidenceValue][]; };
- parseFindingEvidence · function · L10-L36 — function parseFindingEvidence(raw?: string | null): ParsedEvidence | null
