# jepa_service/src/jepa_service/fetch_weights.py

- FetchError · class · L39-L40 — class FetchError(Exception)
- check_url · function · L43-L51 — def check_url(url, what="the URL")
- _HTTPSRedirects · class · L54-L61 — class _HTTPSRedirects(urllib.request.HTTPRedirectHandler)
- redirect_request · method · L59-L61 — def redirect_request(self, req, fp, code, msg, headers, newurl)
- _opener · function · L64-L76 — def _opener()
- _sha256_of · function · L79-L94 — def _sha256_of(path)
- _remove_leftovers · function · L97-L107 — def _remove_leftovers(directory, prefix)
- _reason · function · L110-L115 — def _reason(err)
- fetch · function · L118-L177 — def fetch(url, sha256, out, force=False, max_bytes=MAX_BYTES, deadline=DEADLINE, opener=None)
- _parser · function · L180-L186 — def _parser()
- main · function · L189-L201 — def main(argv=None)
