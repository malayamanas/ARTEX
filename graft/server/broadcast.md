# server/broadcast.go

- Broadcaster · struct · L13-L16 — Broadcaster
- NewBroadcaster · function · L18-L20 — func NewBroadcaster() *Broadcaster
- Subscribe · method · L24-L38 — func (b *Broadcaster) Subscribe(task string) (<-chan db.Activity, func())
- remove · method · L42-L52 — func (b *Broadcaster) remove(task string, ch chan db.Activity)
- Publish · method · L59-L69 — func (b *Broadcaster) Publish(task string, a db.Activity)
