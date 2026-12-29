# web/src/app/(main)/system/notify/_components/channel-form.tsx

- asText · function · L21-L25 — function asText(v: unknown): string
- inputType · function · L28-L32 — function inputType(kind: FieldKind): "text" | "password" | "number"
- ChannelSelectProps · type · L34-L37 — type ChannelSelectProps = Pick<ComponentProps<typeof Select>, "children" | "disabled" | "value" | "onValueChange"> & { id: string; label: string; };
- ChannelSelect · function · L41-L54 — function ChannelSelect({ id, label, children, ...props }: ChannelSelectProps)
- ConfigField · function · L62-L157 — function ConfigField({ def, value, isSecret, onChange, }: { def: FieldDef; value: unknown; isSecret: boolean; onChange: (v: unknown) => void; })
- control · function · L105-L137 — function control()
- FilterSummary · function · L160-L176 — function FilterSummary({ filter }: { filter: NotificationFilter })
