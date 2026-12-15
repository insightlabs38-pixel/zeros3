# Reuse LZRC match-finder slot lookup for the following insert
MA3464 line profiles on the exact curl whole optimizer: find
consumed 720 ms of 5.62 s inclusive; slot resolution line 310 ms,
and the subsequent insert 60 ms inclusive. The insert recalculates
the same three slots and resolves the same head4 value, while
search advances only a local chain cursor. Save the original
resolved head and reuse the already computed slots. Do not change
chain order, position generation, candidate parsing, dictionary
semantics or range coding. Fit this trial to the actual zero-price
migrate recode path, which MA3472's price-specific cap cannot help.

Measure separately on native primed, relocated and unrelated
envelopes. Prove byte identity with original historical golden
vectors, explicit dictionary restore and generation rollover,
and independent full reconstruction. Require a whole planner
holdout before any timing promise or clean patch selection.
