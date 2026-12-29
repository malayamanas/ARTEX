# web/src/components/mention-textarea.tsx

- Props · type · L23-L27 — type Props = Omit<React.ComponentProps<"textarea">, "value" | "onChange" | "ref"> & { value: string; onValueChange: (value: string) => void; inputGroup?: boolean; };
- MentionTextarea · function · L29-L363 — function MentionTextarea({ value, onValueChange, onKeyDown, className, inputGroup, disabled, ...props }: Props)
- loadMore · function · L81-L121 — function loadMore()
- replaceActive · function · L134-L146 — function replaceActive(text: string, close: boolean)
- choose · function · L148-L151 — function choose(index: number)
- keyDown · function · L153-L183 — function keyDown(event: React.KeyboardEvent<HTMLTextAreaElement>)
