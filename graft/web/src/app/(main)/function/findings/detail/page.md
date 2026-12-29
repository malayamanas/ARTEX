# web/src/app/(main)/function/findings/detail/page.tsx

- fmtTime · function · L52-L55 — function fmtTime(ts: string)
- ReviewField · function · L57-L103 — function ReviewField<T extends string>({ label, value, options, optionLabel, readOnly, onChange, children, }: { label: string; value: T; options: readonly T[]; optionLabel: (value: T) => string; readOnly?: boolean; onChange: (value: T) => void; children: React.ReactNode; })
- DetailedReport · function · L105-L135 — function DetailedReport({ report }: { report: string })
- FindingDetailRoute · function · L137-L152 — function FindingDetailRoute()
- FindingDetailInner · function · L154-L389 — function FindingDetailInner({ id, contextTaskId, backHref }: { id: string; contextTaskId: string; backHref: string })
- change · function · L203-L206 — change = (patch: FindingPatch)
- changeSeverity · function · L207-L207 — changeSeverity = (next: Severity)
- changeStatus · function · L208-L208 — changeStatus = (next: FindingStatus)
- changeReportState · function · L209-L210 — changeReportState = (next: FindingReportState)
- FindingDetailPage · function · L392-L398 — function FindingDetailPage()
