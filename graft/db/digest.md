# db/digest.go

- BumpRound · method · L18-L22 — func (s *ExplorationStore) BumpRound() (int64, error)
- RoundNo · method · L25-L29 — func (s *ExplorationStore) RoundNo() (int64, error)
- ColdStamps · method · L34-L56 — func (s *ExplorationStore) ColdStamps() (map[int64]*int64, error)
- StampOp · struct · L59-L63 — StampOp
- ApplyStampOps · method · L66-L87 — func (s *ExplorationStore) ApplyStampOps(ops []StampOp) error
- ContentVersions · method · L90-L106 — func (s *ExplorationStore) ContentVersions() (map[int64]int, error)
- ActiveDigests · method · L110-L118 — func (s *ExplorationStore) ActiveDigests() ([]*Node, error)
- PreparedDigest · struct · L125-L128 — PreparedDigest
- AddDigest · method · L133-L144 — func (s *ExplorationStore) AddDigest(payload map[string]any, memberIDs []int64) (int64, error)
- addDigestTx · method · L147-L167 — func (s *ExplorationStore) addDigestTx(ctx context.Context, tx *sql.Tx, payload map[string]any, memberIDs []int64) (int64, error)
- CoveredMembers · method · L173-L195 — func (s *ExplorationStore) CoveredMembers() (map[int64]int64, error)
- DigestMembers · method · L198-L215 — func (s *ExplorationStore) DigestMembers(digestID int64) ([]int64, error)
- SupersedeDigests · method · L221-L223 — func (s *ExplorationStore) SupersedeDigests(ids []int64) error
- supersedeDigestsTx · method · L227-L239 — func (s *ExplorationStore) supersedeDigestsTx(ctx context.Context, tx *sql.Tx, ids []int64) error
- ReplaceDigests · method · L247-L249 — func (s *ExplorationStore) ReplaceDigests(staleIDs []int64, prepared []PreparedDigest) error
- ReplaceDigestsContext · method · L252-L270 — func (s *ExplorationStore) ReplaceDigestsContext(ctx context.Context, staleIDs []int64, prepared []PreparedDigest) error
- NodeAssets · method · L274-L302 — func (s *ExplorationStore) NodeAssets(ids []int64) (map[int64][]int64, error)
