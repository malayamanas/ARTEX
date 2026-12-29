# skills/homoglyph/scripts/homoglyph.py

- _cp · function · L64-L65 — def _cp(ch: str) -> str
- _script_of · function · L68-L80 — def _script_of(ch: str) -> str
- _mapping_for_policy · function · L83-L91 — def _mapping_for_policy(policy: str) -> dict[str, tuple[str, str]]
- validate_input · function · L94-L104 — def validate_input(text: str, policy: str, max_variants: int) -> None
- _build_entry · function · L107-L115 — def _build_entry(text: str, chars: list[str], changes: list[dict[str, object]]) -> dict[str, object]
- generate_vectors · function · L118-L164 — def generate_vectors(text: str, policy: str = "cyrillic", max_variants: int = 10) -> dict[str, object]
- main · function · L167-L181 — def main(argv: list[str] | None = None) -> int
