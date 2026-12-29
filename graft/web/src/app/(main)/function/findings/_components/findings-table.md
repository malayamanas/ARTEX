# web/src/app/(main)/function/findings/_components/findings-table.tsx

- ReportStateBadge · function · L87-L100 — function ReportStateBadge({ state }: { state?: FindingReportState })
- VerificationBadge · function · L114-L131 — function VerificationBadge({ finding }: { finding: Pick<Finding, "verification_status" | "poe_level"> })
- FindingEdit · interface · L136-L140 — interface FindingEdit
- FindingReport · type · L142-L144 — type FindingReport = | { status: "loading" | "error" } | ({ status: "done" } & Pick<Finding, "report" | "traffic_count" | "report_stale">);
- findingRowKey · function · L149-L152 — function findingRowKey(finding: Finding): string
- isSameFinding · function · L154-L156 — function isSameFinding(left: Finding, right: Finding): boolean
- FindingPatch · type · L160-L163 — type FindingPatch = | { severity: Finding["severity"] } | { status: FindingStatus } | { report_state: FindingReportState };
- withPendingPatches · function · L165-L173 — function withPendingPatches<T extends Finding>( finding: T, pending: { finding: Finding; patch: FindingPatch }[], ): T
- FindingsTableProps · interface · L177-L199 — interface FindingsTableProps
- FindingsTable · function · L203-L603 — function FindingsTable({ items: confirmedItems, selectedIds, onToggleSelected, onToggleSelectedPage, expandedKey, onToggleRow, reports, onRetryReport, edit, onEditChange, saving, onSave, onStatusChange, onReportStateChange, onRetest, activeRetests, onDeepen, onDelete, selectAllLabel = t("Select all on this page"), }: FindingsTableProps)
