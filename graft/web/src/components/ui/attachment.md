# web/src/components/ui/attachment.tsx

- Attachment · function · L26-L46 — function Attachment({ className, state = "done", size = "default", orientation = "horizontal", ...props }: React.ComponentProps<"div"> & VariantProps<typeof attachmentVariants> & { state?: "idle" | "uploading" | "processing" | "error" | "done" })
- AttachmentMedia · function · L64-L77 — function AttachmentMedia({ className, variant = "icon", ...props }: React.ComponentProps<"div"> & VariantProps<typeof attachmentMediaVariants>)
- AttachmentContent · function · L79-L93 — function AttachmentContent({ className, ...props }: React.ComponentProps<"div">)
- AttachmentTitle · function · L95-L109 — function AttachmentTitle({ className, ...props }: React.ComponentProps<"span">)
- AttachmentDescription · function · L111-L126 — function AttachmentDescription({ className, ...props }: React.ComponentProps<"span">)
- AttachmentActions · function · L128-L142 — function AttachmentActions({ className, ...props }: React.ComponentProps<"div">)
- AttachmentAction · function · L144-L159 — function AttachmentAction({ className, variant, size = "icon-xs", ...props }: React.ComponentProps<typeof Button>)
- AttachmentTrigger · function · L161-L179 — function AttachmentTrigger({ className, asChild = false, type, ...props }: React.ComponentProps<"button"> & { asChild?: boolean })
- AttachmentGroup · function · L181-L192 — function AttachmentGroup({ className, ...props }: React.ComponentProps<"div">)
