# cvss/cvss.go

- Vector · struct · L19-L28 — Vector
- Parse · function · L53-L85 — func Parse(s string) (Vector, error)
- Canonical · function · L89-L95 — func Canonical(s string) (string, error)
- String · method · L98-L101 — func (v Vector) String() string
- Score · method · L107-L123 — func (v Vector) Score() float64
- Rating · method · L128-L130 — func (v Vector) Rating() string
- RatingForScore · function · L133-L146 — func RatingForScore(score float64) string
- roundUp · function · L152-L158 — func roundUp(input float64) float64
- avWeight · function · L160-L172 — func avWeight(v string) float64
- acWeight · function · L174-L182 — func acWeight(v string) float64
- prWeight · method · L186-L202 — func (v Vector) prWeight() float64
- uiWeight · function · L204-L212 — func uiWeight(v string) float64
- impactWeight · function · L214-L222 — func impactWeight(v string) float64
