# jepa_service/tests/test_checkpoint.py

- net · function · L22-L24 — def net()
- info_of · function · L27-L31 — def info_of(**over)
- write · function · L34-L37 — def write(path, state, meta)
- test_gated_residual_checkpoint_round_trip · function · L40-L52 — def test_gated_residual_checkpoint_round_trip(tmp_path)
- test_legacy_metadata_defaults_gated_residual · function · L55-L64 — def test_legacy_metadata_defaults_gated_residual(tmp_path)
- test_legacy_version_rejects_gated_flag · function · L67-L75 — def test_legacy_version_rejects_gated_flag(tmp_path)
- test_round_trip · function · L78-L100 — def test_round_trip(tmp_path, net)
- test_pickle_is_refused_and_never_run · function · L103-L121 — def test_pickle_is_refused_and_never_run(tmp_path, net, serve_on)
- Payload · class · L106-L108 — class Payload
- __reduce__ · method · L107-L108 — def __reduce__(self)
- test_description_is_checked · function · L147-L150 — def test_description_is_checked(tmp_path, net, raw)
- test_description_is_required · function · L153-L157 — def test_description_is_required(tmp_path, net)
- test_tensors_must_be_those_of_the_model · function · L160-L172 — def test_tensors_must_be_those_of_the_model(tmp_path, net)
- test_size_limit · function · L175-L179 — def test_size_limit(tmp_path, net, monkeypatch)
- test_service_resolves_the_auto_device · function · L182-L186 — def test_service_resolves_the_auto_device(tmp_path, net, monkeypatch)
