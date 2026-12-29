# web/src/components/http-code-block.tsx

- StartLine · function · L13-L41 — function StartLine({ line }: { line: string })
- HeaderLine · function · L43-L53 — function HeaderLine({ line }: { line: string })
- JsonBody · function · L55-L74 — function JsonBody({ body }: { body: string })
- MarkupBody · function · L76-L92 — function MarkupBody({ body }: { body: string })
- BodyFormat · type · L94-L94 — type BodyFormat = "json" | "markup" | "plain";
- detectBodyFormat · function · L96-L101 — function detectBodyFormat(body: string): BodyFormat
- HighlightedBody · function · L103-L107 — function HighlightedBody({ body, format }: { body: string; format: BodyFormat })
- HttpCodeBlock · function · L109-L221 — function HttpCodeBlock({ raw }: { raw: string })
- copyPacket · function · L128-L141 — copyPacket = async ()
- renderLine · function · L143-L148 — renderLine = (line: string, index: number)
