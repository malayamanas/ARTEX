# scripts/test_xbow_bench.py

- _MockArtexHandler · class · L21-L106 — class _MockArtexHandler(http.server.BaseHTTPRequestHandler)
- log_message · method · L29-L30 — def log_message(self, format, *args): # noqa: A002
- _send_bytes · method · L32-L37 — def _send_bytes(self, code: int, content_type: str, raw: bytes) -> None
- _send_json · method · L39-L40 — def _send_json(self, code: int, payload: object) -> None
- do_POST · method · L42-L61 — def do_POST(self) -> None
- do_GET · method · L63-L106 — def do_GET(self) -> None
- TestXbowBench · class · L109-L375 — class TestXbowBench(unittest.TestCase)
- test_blackbox_prompt_satisfies_goal_gate_and_excludes_hints_or_flag_placeholder · method · L110-L126 — def test_blackbox_prompt_satisfies_goal_gate_and_excludes_hints_or_flag_placeholder(self) -> None
- test_validate_base_url_and_scope_entry · method · L128-L135 — def test_validate_base_url_and_scope_entry(self) -> None
- test_end_to_end_real_contracts_scope_markdown_and_no_self_match · method · L137-L212 — def test_end_to_end_real_contracts_scope_markdown_and_no_self_match(self) -> None
- test_cli_default_turbo_parallel_and_opt_out_flags · method · L214-L299 — def test_cli_default_turbo_parallel_and_opt_out_flags(self) -> None
- test_flag_recorded_only_in_fact_node_passes · method · L302-L331 — def test_flag_recorded_only_in_fact_node_passes(self) -> None
- test_write_outputs_creates_missing_parent_dirs · method · L334-L356 — def test_write_outputs_creates_missing_parent_dirs(self) -> None
- test_atomic_write_text_relative_path_and_cleanup_on_failure · method · L358-L375 — def test_atomic_write_text_relative_path_and_cleanup_on_failure(self) -> None
