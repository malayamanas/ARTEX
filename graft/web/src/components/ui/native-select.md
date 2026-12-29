# web/src/components/ui/native-select.tsx

- NativeSelectProps · type · L6-L8 — type NativeSelectProps = Omit<React.ComponentProps<"select">, "size"> & { size?: "sm" | "default" }
- NativeSelect · function · L10-L36 — function NativeSelect({ className, size = "default", dir, ...props }: NativeSelectProps)
- NativeSelectOption · function · L38-L49 — function NativeSelectOption({ className, ...props }: React.ComponentProps<"option">)
- NativeSelectOptGroup · function · L51-L62 — function NativeSelectOptGroup({ className, ...props }: React.ComponentProps<"optgroup">)
