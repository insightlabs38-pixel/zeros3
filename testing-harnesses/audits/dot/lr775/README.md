# LR775: don't blindly regrow a descriptor window after 413

Use MA2600 and MA2644's measured per-object descriptor
sizes as fixed fixture weights. The model approximates the
16 MiB receiver's response budget, including per-item
envelope allowance. It measures calls, refused encoding
work, and ensures each accepted item is counted exactly
once. It is deterministic, not a network benchmark.

Classic [AIMD](https://www.rfc-editor.org/info/rfc5681/)
motivates gradual recovery after a decrease. For this
problem, though, a consecutive lightly loaded patch says
little about the next large metadata run. In the burst
fixture, gradual growth reduced calls 33→27 but doubled
refused encoding (~16.8→33.6 MB). More aggressive estimated
growth encoded ~67.2 MB that it never sent. Neither should
be picked by call count alone.

A bounded receiver hint gives a more direct signal: if
the server actually observed a safe prefix before 413,
try that size next. For fixed wide rows the model predicts
23→14 calls with one refusal either way; bursty 33→19
without more refused encoding. The hint is conservative
only for an unchanged prefix, and limits still must be
enforced. Ignore invalid or stale values, preserve old
fallback, and verify with real signed mixed/legacy windows
before adopting.
