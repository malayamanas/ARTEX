# jepa_service/tests/test_auth.py

- _routes · function · L10-L16 — def _routes(wire)
- test_every_route_needs_the_token · function · L19-L27 — def test_every_route_needs_the_token(call, wire, token)
- test_right_token_passes · function · L30-L38 — def test_right_token_passes(call, wire, token)
- test_auth_comes_before_any_other_check · function · L41-L48 — def test_auth_comes_before_any_other_check(call)
- test_logs_hold_neither_token_nor_body · function · L51-L61 — def test_logs_hold_neither_token_nor_body(call, token, caplog)
- test_short_token_is_refused · function · L64-L67 — def test_short_token_is_refused(tmp_path)
- test_main_refuses_to_start_without_token · function · L70-L74 — def test_main_refuses_to_start_without_token(monkeypatch)
- test_unexpanded_token_is_refused · function · L82-L86 — def test_unexpanded_token_is_refused(tmp_path)
- test_main_refuses_to_start_with_an_unexpanded_token · function · L89-L101 — def test_main_refuses_to_start_with_an_unexpanded_token(monkeypatch, caplog)
- listen · function · L90-L91 — def listen(*args, **kwargs)
- test_parse_addr_handles_ipv4_and_bracketed_ipv6 · function · L104-L109 — def test_parse_addr_handles_ipv4_and_bracketed_ipv6()
- test_make_server_binds_ipv6_loopback · function · L112-L130 — def test_make_server_binds_ipv6_loopback(tmp_path, token)
