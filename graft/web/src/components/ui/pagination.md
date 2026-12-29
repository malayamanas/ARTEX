# web/src/components/ui/pagination.tsx

- Pagination · function · L8-L18 — function Pagination({ className, ...props }: React.ComponentProps<"nav">)
- PaginationContent · function · L20-L31 — function PaginationContent({ className, ...props }: React.ComponentProps<"ul">)
- PaginationItem · function · L33-L35 — function PaginationItem({ ...props }: React.ComponentProps<"li">)
- PaginationLinkProps · type · L37-L40 — type PaginationLinkProps = { isActive?: boolean } & Pick<React.ComponentProps<typeof Button>, "size"> & React.ComponentProps<"a">
- PaginationLink · function · L42-L63 — function PaginationLink({ className, isActive, size = "icon", ...props }: PaginationLinkProps)
- PaginationPrevious · function · L65-L81 — function PaginationPrevious({ className, text = t("Previous"), ...props }: React.ComponentProps<typeof PaginationLink> & { text?: string })
- PaginationNext · function · L83-L99 — function PaginationNext({ className, text = t("Next"), ...props }: React.ComponentProps<typeof PaginationLink> & { text?: string })
- PaginationEllipsis · function · L101-L118 — function PaginationEllipsis({ className, ...props }: React.ComponentProps<"span">)
