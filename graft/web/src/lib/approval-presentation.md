# web/src/lib/approval-presentation.ts

- ApprovalPresentationRow · type · L1-L4 — type ApprovalPresentationRow = { tool_name?: string; reason?: string; };
- ApprovalCommandRow · type · L6-L10 — type ApprovalCommandRow = { tool_name?: string; tool_input?: Record<string, unknown> | null; effective_command?: string; };
- approvalTitle · function · L16-L34 — function approvalTitle(row: ApprovalPresentationRow | null | undefined, fallbackTool = ""): string
- approvalReason · function · L38-L42 — function approvalReason(reason: string | undefined): string
- approvalCommand · function · L48-L62 — function approvalCommand( row: ApprovalCommandRow | null | undefined, detail?: ApprovalCommandRow | null | undefined, ): string | undefined
- approvalArgumentsPreview · function · L66-L71 — function approvalArgumentsPreview(row: ApprovalCommandRow | null | undefined): string
