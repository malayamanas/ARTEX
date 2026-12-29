# web/src/components/approval-execution-focus.tsx

- useApprovalFocus · function · L11-L58 — function useApprovalFocus({ taskId, conversationId }: { taskId?: string; conversationId?: number })
- HistoryPage · type · L60-L60 — type HistoryPage = { items: Activity[]; hasMore: boolean };
- useApprovalHistory · function · L64-L105 — function useApprovalHistory( source: InterceptExecution | undefined, loaded: boolean, items: Activity[], loadPage: (before: number) => Promise<HistoryPage>, mergePage: (page: HistoryPage) => void, )
- ApprovalExecutionFocus · function · L107-L141 — function ApprovalExecutionFocus({ focus, history, }: { focus: ReturnType<typeof useApprovalFocus>; history: ReturnType<typeof useApprovalHistory>; })
