# web/src/lib/utils.ts

- cn · function · L6-L8 — function cn(...inputs: ClassValue[])
- isRadixOverlayOpenNow · function · L20-L37 — function isRadixOverlayOpenNow(): boolean
- InteractOutsideEvent · type · L51-L51 — type InteractOutsideEvent = { detail: { originalEvent: Event }; preventDefault(): void };
- preventDismissUnlessOverlayClick · function · L61-L68 — function preventDismissUnlessOverlayClick( e: InteractOutsideEvent, overlaySlot: "sheet-overlay" | "dialog-overlay", ): void
- copyText · function · L73-L112 — async function copyText(text: string): Promise<boolean>
- getInitials · function · L114-L126 — getInitials = (str: string): string
- formatCurrency · function · L128-L154 — function formatCurrency( amount: number, opts?: { currency?: string; locale?: string; minimumFractionDigits?: number; maximumFractionDigits?: number; noDecimals?: boolean; }, )
