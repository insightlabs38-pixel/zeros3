# MA1164: qualify clean shared legacy JSON replay guard

Remove the duplicated diagnostic stock scanner and mode flag from the MA1163 shared-path candidate. On exact integrated DF69/70, keep compile-time shared fast scanner, nil projection for small legacy JSON, existing 640-byte payload guard for the checked direct projection and original JSON fallback. Compact binary replay is untouched.

Full patch zero-fuzz and strict producer check, exact native short/long live-vs-reopen histories, DF69 binary/JSON equivalence and full replay controls in ordinary/race. This qualifies the artifact, not a new speedup. The old format survives without changes.
