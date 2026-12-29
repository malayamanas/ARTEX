# jepa_service/src/jepa_service/features.py

- _int · function · L43-L44 — def _int(lo, hi)
- _number · function · L47-L49 — def _number(x): # NaN fails both comparisons; the bound keeps the value finite as float32.
- _string · function · L52-L53 — def _string(x)
- _word · function · L56-L57 — def _word(words)
- _check · function · L88-L94 — def _check(obj, rules, what): # The messages name the field only, never the value that failed.
- validate_obs · function · L97-L98 — def validate_obs(obj)
- validate_act · function · L101-L102 — def validate_act(obj)
- _reject_constant · function · L105-L106 — def _reject_constant(_name)
- parse_json · function · L109-L111 — def parse_json(data)
- _one_hot · function · L114-L117 — def _one_hot(index, size)
- _project · function · L120-L125 — def _project(field, s, size)
- encode_obs · function · L128-L146 — def encode_obs(obs)
- encode_act · function · L149-L160 — def encode_act(act)
