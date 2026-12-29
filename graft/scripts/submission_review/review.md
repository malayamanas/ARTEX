# scripts/submission_review/review.py

- _untrusted · function · L47-L49 — def _untrusted(msg: str) -> typing.NoReturn
- llm · function · L69-L88 — def llm(base: str, key: str, model: str, user: str, max_tokens: int = 3000) -> str
- _find_prose_bracket_close · function · L91-L111 — def _find_prose_bracket_close(raw: str, start: int) -> int | None
- _contains_dict · function · L114-L122 — def _contains_dict(value: object) -> bool
- _extract_json_array · function · L125-L158 — def _extract_json_array(raw: str) -> list
- parse_verdicts · function · L161-L184 — def parse_verdicts(raw: str, *, require_all_checks: bool = False) -> list[dict]
- battery · function · L187-L204 — def battery(base: str, key: str, model: str, rules: dict) -> None
- main · function · L207-L275 — def main() -> None
