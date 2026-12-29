# db/constraints.go

- ConstraintPolicySnapshot · struct · L17-L22 — ConstraintPolicySnapshot
- expConstraintState · struct · L24-L28 — expConstraintState
- constraintRevisionState · struct · L34-L37 — constraintRevisionState
- beginWrite · method · L39-L51 — func (c *constraintRevisionState) beginWrite(expID int64)
- finishWrite · method · L53-L73 — func (c *constraintRevisionState) finishWrite(expID int64, committed bool, stampErr error)
- state · method · L75-L83 — func (c *constraintRevisionState) state(expID int64) (rev uint64, inFlight int, uncertain bool)
- ConstraintStartSnapshot · method · L87-L101 — func (s *ExplorationStore) ConstraintStartSnapshot() ConstraintPolicySnapshot
- CheckDenyConstraintsForStart · method · L107-L148 — func (s *ExplorationStore) CheckDenyConstraintsForStart(ctx context.Context, start ConstraintPolicySnapshot, hasStart bool) error
- Constraint · struct · L153-L160 — Constraint
- ListConstraints · method · L164-L182 — func (s *ExplorationStore) ListConstraints() ([]Constraint, error)
- AddConstraint · method · L185-L216 — func (s *ExplorationStore) AddConstraint(kind, text, origin string) (int64, error)
- UpdateConstraint · method · L220-L253 — func (s *ExplorationStore) UpdateConstraint(id int64, kind, text string) error
- DeleteConstraint · method · L257-L266 — func (s *ExplorationStore) DeleteConstraint(id int64) error
