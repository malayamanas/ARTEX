# db/finding_chain_store.go

- ChainInput · struct · L13-L19 — ChainInput
- severityRankValue · function · L21-L33 — func severityRankValue(sev string) int
- RecordChain · method · L42-L100 — func (s *ExplorationStore) RecordChain(ctx context.Context, in ChainInput) (int64, error)
- ChainProven · method · L107-L125 — func (s *ExplorationStore) ChainProven(ctx context.Context, chainNodeID int64, exchangeExists func(context.Context, string) (bool, error)) (bool, error)
- ChainMembers · method · L129-L142 — func (s *ExplorationStore) ChainMembers(ctx context.Context, chainNodeID int64) ([]int64, error)
