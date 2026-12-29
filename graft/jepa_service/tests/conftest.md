# jepa_service/tests/conftest.py

- token · function · L16-L17 — def token()
- wire · function · L21-L25 — def wire()
- load · function · L23-L24 — def load(name)
- http_call · function · L28-L40 — def http_call(port, method, path, body=None, token=TOKEN, headers=None)
- serve_on · function · L44-L58 — def serve_on()
- start · function · L48-L53 — def start(checkpoint)
- call · function · L62-L64 — def call(serve_on, tmp_path)
- _unit · function · L67-L71 — def _unit(key)
- _obs · function · L74-L79 — def _obs(asset, endpoint)
- synthetic_transitions · function · L94-L123 — def synthetic_transitions(seed=0, hosts=("alpha.test", "beta.test"), cells=30, steps=6, task_id=1)
- make_transitions · function · L127-L128 — def make_transitions()
