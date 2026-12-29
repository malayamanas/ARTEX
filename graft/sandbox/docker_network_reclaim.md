# sandbox/docker_network_reclaim.go

- addressPoolsFull · function · L22-L25 — func addressPoolsFull(msg string) bool
- reclaimTaskNetworks · method · L34-L82 — func (b *DockerBackend) reclaimTaskNetworks(ctx context.Context) (int, error)
- reclaimTaskNetwork · method · L87-L109 — func (b *DockerBackend) reclaimTaskNetwork(ctx context.Context, taskID, generation, id, name string) (bool, error)
- networkUser · struct · L112-L117 — networkUser
- listNetworkUsers · method · L122-L128 — func (b *DockerBackend) listNetworkUsers(ctx context.Context) ([]networkUser, error)
- networkInUse · function · L132-L144 — func networkInUse(containers []networkUser, id, name string) bool
- dockerList · method · L146-L156 — func (b *DockerBackend) dockerList(ctx context.Context, path string, out any) error
