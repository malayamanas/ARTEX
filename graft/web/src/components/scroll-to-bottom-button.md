# web/src/components/scroll-to-bottom-button.tsx

- ScrollMetrics · interface · L15-L19 — interface ScrollMetrics
- StickyScrollTracker · interface · L21-L25 — interface StickyScrollTracker
- isViewportAtBottom · function · L27-L30 — function isViewportAtBottom(el: ScrollMetrics, threshold = DEFAULT_BOTTOM_THRESHOLD): boolean
- scrollTopAfterPrepend · function · L32-L42 — function scrollTopAfterPrepend( current: ScrollMetrics, previous: Pick<ScrollMetrics, "scrollTop" | "scrollHeight">, jumped: boolean, ): number | null
- scrollViewportToBottom · function · L44-L53 — function scrollViewportToBottom( el: Pick<HTMLElement, "scrollTop" | "scrollHeight"> & Partial<Pick<HTMLElement, "scrollTo">>, behavior: ScrollBehavior = "instant", ): void
- stepStickyScrollOnScroll · function · L55-L84 — function stepStickyScrollOnScroll( tracker: StickyScrollTracker, metrics: ScrollMetrics, threshold = DEFAULT_BOTTOM_THRESHOLD, ): { next: StickyScrollTracker; showButton: boolean }
- UseStickyBottomScrollOptions · interface · L86-L96 — interface UseStickyBottomScrollOptions
- useStickyBottomScroll · function · L98-L243 — function useStickyBottomScroll({ getViewport, contentRef, atBottomRef: externalAtBottomRef, rebindKey, autoScroll = true, suppressAutoScroll = false, ignoreScroll, onScroll, threshold = DEFAULT_BOTTOM_THRESHOLD, }: UseStickyBottomScrollOptions)
- handleScroll · function · L196-L218 — handleScroll = ()
- ScrollToBottomButton · function · L245-L271 — function ScrollToBottomButton({ visible, onClick, className, }: { visible: boolean; onClick: () => void; className?: string; })
- ScrollToEndArea · function · L273-L315 — function ScrollToEndArea({ children, className, viewportClassName, buttonClassName, autoScroll = false, contentKey, threshold = DEFAULT_BOTTOM_THRESHOLD, }: { children: React.ReactNode; className?: string; viewportClassName?: string; buttonClassName?: string; autoScroll?: boolean; contentKey?: unknown; threshold?: number; })
