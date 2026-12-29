# web/src/components/copy-button.tsx

- CopyButtonProps · type · L12-L21 — type CopyButtonProps = { // text to copy; empty disables the button. text: string | null | undefined; // toast message shown after a successful copy, defaults to "Copied". successMessage?: string; label?: React.ReactNode; size?: React.ComponentProps<typeof Button>["size"]; variant?: React.ComponentProps<typeof Button>["variant"]; className?: string; };
- CopyButton · function · L25-L66 — function CopyButton({ text, successMessage = t("Copied"), label = t("Copy"), size = "sm", variant = "outline", className, }: CopyButtonProps)
- handleCopy · function · L44-L58 — async function handleCopy()
