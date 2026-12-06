# MA157: verified dictionary reads under a cold concurrent miss

Pivot after three laps of training and pricing. In dictFor (~9760),
a verified dictionary value is process-wide cached by (pack path,
digest), but concurrent cache misses can each open the same pack or
decode the same remote-sidecar record before any is inserted. Audit
cold miss amplification separately from warm cache lock contention.

Compare: bounded exact same-key in-flight sharing, an independent
warm-hit lock variant, and no-change controls. Preserve the original
path-and-digest identity, dictionary copy fallback, proof and cache
eviction. A transient failure must not be pinned or prevent a fresh
verified retry; no sharing of arbitrary bytes across packs or of
unverified blocks. Check distinct keys, bursty mixed keys, local and
shaped native remote packs with an actual dictionary, counterfeit or
damaged dictionary-copy refusal only through existing defensive tests,
and race. Do not overlap with the stub index cache (MA149) or DF47/48.
