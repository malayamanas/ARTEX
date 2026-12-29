# skills/api-recon/scripts/test_harvest_static.py

- LocalJsNameTests · class · L7-L61 — class LocalJsNameTests(unittest.TestCase)
- assertNamed · method · L8-L11 — def assertNamed(self, url, expected)
- test_name_keeps_the_url_path · method · L13-L16 — def test_name_keeps_the_url_path(self)
- test_same_url_always_gets_the_same_name · method · L18-L20 — def test_same_url_always_gets_the_same_name(self)
- test_distinct_urls_get_distinct_names · method · L22-L35 — def test_distinct_urls_get_distinct_names(self)
- test_untrusted_path_stays_a_single_filename · method · L37-L42 — def test_untrusted_path_stays_a_single_filename(self)
- test_long_path_fits_in_a_filename · method · L44-L45 — def test_long_path_fits_in_a_filename(self)
- test_non_js_is_skipped · method · L47-L50 — def test_non_js_is_skipped(self)
- test_reserved_names_are_prefixed · method · L52-L56 — def test_reserved_names_are_prefixed(self)
- test_names_that_only_start_like_a_device_are_kept · method · L58-L61 — def test_names_that_only_start_like_a_device_are_kept(self)
