# web/src/components/ui/command.tsx

- Command · function · L21-L35 — function Command({ className, ...props }: React.ComponentProps<typeof CommandPrimitive>)
- CommandDialog · function · L37-L67 — function CommandDialog({ title = t("Command Palette"), description = t("Search for a command to run..."), children, className, showCloseButton = false, ...props }: React.ComponentProps<typeof Dialog> & { title?: string description?: string className?: string showCloseButton?: boolean })
- CommandInput · function · L69-L90 — function CommandInput({ className, ...props }: React.ComponentProps<typeof CommandPrimitive.Input>)
- CommandList · function · L92-L106 — function CommandList({ className, ...props }: React.ComponentProps<typeof CommandPrimitive.List>)
- CommandEmpty · function · L108-L119 — function CommandEmpty({ className, ...props }: React.ComponentProps<typeof CommandPrimitive.Empty>)
- CommandGroup · function · L121-L135 — function CommandGroup({ className, ...props }: React.ComponentProps<typeof CommandPrimitive.Group>)
- CommandSeparator · function · L137-L148 — function CommandSeparator({ className, ...props }: React.ComponentProps<typeof CommandPrimitive.Separator>)
- CommandItem · function · L150-L168 — function CommandItem({ className, children, ...props }: React.ComponentProps<typeof CommandPrimitive.Item>)
- CommandShortcut · function · L170-L184 — function CommandShortcut({ className, ...props }: React.ComponentProps<"span">)
