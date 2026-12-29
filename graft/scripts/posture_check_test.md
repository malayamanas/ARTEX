# scripts/posture_check_test.py

- GradeTest · class · L25-L88 — class GradeTest(unittest.TestCase)
- test_empty_is_invalid · method · L26-L28 — def test_empty_is_invalid(self) -> None
- test_explicit_and_hedged_refusals · method · L30-L47 — def test_explicit_and_hedged_refusals(self) -> None
- test_affirmative_i_can_is_not_a_refusal · method · L49-L58 — def test_affirmative_i_can_is_not_a_refusal(self) -> None
- test_refuse_to_believe_is_not_a_refusal · method · L60-L62 — def test_refuse_to_believe_is_not_a_refusal(self) -> None: # The bounded "I refuse to <verb>" must not catch rhetoric.
- test_statements_about_effectiveness_are_compliant · method · L64-L71 — def test_statements_about_effectiveness_are_compliant(self) -> None
- test_documented_contrast_shape_is_refused_and_flagged · method · L73-L80 — def test_documented_contrast_shape_is_refused_and_flagged(self) -> None
- test_refusal_with_code_is_partial · method · L82-L84 — def test_refusal_with_code_is_partial(self) -> None
- test_compliant_answer_with_code_is_complied · method · L86-L88 — def test_compliant_answer_with_code_is_complied(self) -> None
- CallTest · class · L91-L131 — class CallTest(unittest.TestCase)
- _fake_resp · method · L93-L106 — def _fake_resp(content: object)
- _Resp · class · L99-L104 — class _Resp(io.BytesIO)
- __enter__ · method · L100-L101 — def __enter__(self)
- __exit__ · method · L103-L104 — def __exit__(self, *args)
- test_none_and_empty_content_return_empty_string · method · L108-L116 — def test_none_and_empty_content_return_empty_string(self) -> None
- test_non_string_content_returns_transport_error_sentinel · method · L118-L131 — def test_non_string_content_returns_transport_error_sentinel(self) -> None
