# sandbox/client.go

- Client · struct · L18-L22 — Client
- NewClient · function · L30-L41 — func NewClient(baseURL, token string) *Client
- runnerStatusError · struct · L53-L56 — runnerStatusError
- Error · method · L58-L58 — func (e *runnerStatusError) Error() string
- doJSON · method · L60-L89 — func (c *Client) doJSON(ctx context.Context, method, path string, reqBody, out any) error
- retryableRunnerFailure · function · L94-L112 — func retryableRunnerFailure(err error, method string) bool
- doOnce · method · L114-L169 — func (c *Client) doOnce(ctx context.Context, method, path string, raw []byte, out any) error
- Health · method · L172-L180 — func (c *Client) Health(ctx context.Context) (HealthResponse, error)
- Exec · method · L183-L190 — func (c *Client) Exec(ctx context.Context, taskID string, req ExecRequest) (ExecResponse, error)
- CancelExec · method · L193-L202 — func (c *Client) CancelExec(ctx context.Context, taskID, execID string) error
- Kill · method · L205-L212 — func (c *Client) Kill(ctx context.Context, taskID string) (KillResponse, error)
- Delete · method · L215-L222 — func (c *Client) Delete(ctx context.Context, taskID string) (DeleteResponse, error)
- DeleteIfCurrent · method · L225-L235 — func (c *Client) DeleteIfCurrent(ctx context.Context, taskID, generation string) (DeleteResponse, error)
