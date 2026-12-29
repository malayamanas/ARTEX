# db/traffic_rewrite.go

- TrafficRewriteRule · struct · L25-L36 — TrafficRewriteRule
- scanTrafficRewriteRule · function · L40-L52 — func scanTrafficRewriteRule(row interface{ Scan(...any) error }) (TrafficRewriteRule, error)
- sealTrafficRewriteRule · function · L54-L60 — func sealTrafficRewriteRule(r TrafficRewriteRule) (matchers, actions string, err error)
- ListTrafficRewriteRules · method · L64-L79 — func (d *DB) ListTrafficRewriteRules() ([]TrafficRewriteRule, error)
- GetTrafficRewriteRule · method · L82-L84 — func (d *DB) GetTrafficRewriteRule(id int64) (TrafficRewriteRule, error)
- trafficRewriteTx · method · L88-L101 — func (d *DB) trafficRewriteTx(fn func(tx *sql.Tx) error) error
- trafficRewriteEnabledRoom · function · L105-L114 — func trafficRewriteEnabledRoom(tx *sql.Tx, id int64) error
- CreateTrafficRewriteRule · method · L118-L143 — func (d *DB) CreateTrafficRewriteRule(r TrafficRewriteRule) (out TrafficRewriteRule, err error)
- UpdateTrafficRewriteRule · method · L149-L176 — func (d *DB) UpdateTrafficRewriteRule(id int64, edit func(stored TrafficRewriteRule) (TrafficRewriteRule, error)) (out TrafficRewriteRule, err error)
- ToggleTrafficRewriteRule · method · L180-L189 — func (d *DB) ToggleTrafficRewriteRule(id int64, enabled bool) error
- DeleteTrafficRewriteRule · method · L192-L194 — func (d *DB) DeleteTrafficRewriteRule(id int64) error
- oneRow · function · L196-L204 — func oneRow(res sql.Result, err error) error
