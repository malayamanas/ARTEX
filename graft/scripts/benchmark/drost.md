# scripts/benchmark/drost.py

- random_flag · function · L41-L43 — def random_flag() -> str
- validate_flag · function · L46-L50 — def validate_flag(flag: str) -> None
- validate_challenge · function · L53-L55 — def validate_challenge(challenge: str) -> None
- challenge_dir · function · L58-L63 — def challenge_dir(repo: str, challenge: str) -> pathlib.Path
- repo_sha · function · L66-L73 — def repo_sha(repo: str) -> str
- compose_project · function · L76-L78 — def compose_project(challenge: str, run_id: str) -> str
- host_port · function · L81-L86 — def host_port(output: str) -> int
- published_host_port · function · L89-L106 — def published_host_port(ports_json: str) -> int | None
- container_host_port · function · L109-L124 — def container_host_port(project: str, cdir: pathlib.Path) -> int
- derive_ground_truth · function · L127-L173 — def derive_ground_truth(repo: str, challenge: str) -> dict
- finding_texts · function · L176-L178 — def finding_texts(findings: list[dict]) -> list[str]
- flag_in_texts · function · L181-L182 — def flag_in_texts(flag: str, texts: list[str]) -> bool
- _compose · function · L185-L191 — def _compose(project: str, cdir: pathlib.Path, argv: list[str], timeout: int, check: bool = True) -> subprocess.CompletedProcess
- deploy · function · L194-L231 — def deploy(repo: str, challenge: str, flag: str, run_id: str) -> dict
- teardown · function · L234-L238 — def teardown(project: str, cdir: str) -> None
