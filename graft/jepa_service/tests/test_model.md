# jepa_service/tests/test_model.py

- fitted · function · L12-L19 — def fitted(make_transitions)
- test_latents_do_not_collapse · function · L22-L26 — def test_latents_do_not_collapse(fitted)
- test_uncertainty_is_higher_out_of_distribution · function · L29-L45 — def test_uncertainty_is_higher_out_of_distribution(fitted, make_transitions)
- test_target_encoder_gets_no_gradient · function · L48-L66 — def test_target_encoder_gets_no_gradient(make_transitions)
- test_auto_device_is_cuda_then_mps_then_cpu · function · L70-L75 — def test_auto_device_is_cuda_then_mps_then_cpu(monkeypatch, cuda, mps, want)
- test_gated_residual_scales_heads_but_uncertainty_stays_on_raw_heads · function · L79-L105 — def test_gated_residual_scales_heads_but_uncertainty_stays_on_raw_heads()
