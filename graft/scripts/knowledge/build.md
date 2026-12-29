# scripts/knowledge/build.py

- fetch · function · L53-L56 — def fetch(url: str) -> bytes
- digest · function · L59-L60 — def digest(raw: bytes) -> str
- clip · function · L63-L67 — def clip(text: str, limit: int) -> tuple[str, bool]
- attack_entries · function · L70-L102 — def attack_entries(raw: bytes) -> list[dict]
- wstg_entries · function · L105-L121 — def wstg_entries(raw: bytes) -> list[dict]
- cwe_entries · function · L124-L147 — def cwe_entries(raw_zip: bytes) -> list[dict]
- write_json · function · L150-L152 — def write_json(path: Path, value: object) -> None
- main · function · L155-L240 — def main() -> int
