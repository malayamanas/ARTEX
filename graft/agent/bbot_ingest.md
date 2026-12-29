# agent/bbot_ingest.go

- bbotEvent · struct · L32-L42 — bbotEvent
- bbotIngest · struct · L45-L53 — bbotIngest
- bbotRawEvent · struct · L57-L67 — bbotRawEvent
- parseBbotJSONL · function · L92-L120 — func parseBbotJSONL(r io.Reader) (bbotIngest, error)
- readBbotLine · function · L125-L159 — func readBbotLine(br *bufio.Reader) (line []byte, oversize bool, err error)
- bbotTyped · function · L162-L186 — func bbotTyped(raw bbotRawEvent) bbotEvent
- bbotToken · function · L188-L193 — func bbotToken(s string) string
- bbotQuote · function · L198-L217 — func bbotQuote(data, dataJSON json.RawMessage) string
- quoteBbotText · function · L222-L232 — func quoteBbotText(s string) string
- assetItems · method · L236-L261 — func (in bbotIngest) assetItems() []assetInputItem
