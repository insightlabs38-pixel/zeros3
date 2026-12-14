# LR872 · Is plan-cache priority worth spending per allocated block?

Production decides admission by producer kind and last use, reserving
at least one 4 KiB block per entry, and protects keys read in the
current pass. A cached entry saves recomputation, not origin I/O.
Compare real cache event traces from repeated optimizer scopes and
age shifts with a price-per-allocated-byte rule at identical budgets.
Keep actual checkout, formats, validation, and production policies
unchanged in the first experiment.

Read the admission classification in [CacheSack, ATC 2022](https://www.usenix.org/system/files/atc22-yang-tzu-wei.pdf),
the separation of useful work from hit count in [Baleen, FAST 2024](https://www.usenix.org/conference/fast24/presentation/wong),
and the decision overhead accounting in [3L-Cache, FAST 2025](https://www.usenix.org/conference/fast25/presentation/zhou-wenbin).
Only transfer the measurement design. Do not train a predictor or
interpret the ordinal kind rank as elapsed time. Report the actual
hit/write/block counts by kind, sensitivity to plausible cost ratios,
and losses under working-set shift. Use retrospective exact packing
only as a ceiling, never as an online result. If the two policies tie
or the rank weights decide direction, stop at the negative result.

A fixed trace is not a full optimizer replay: a candidate-set cache hit
can suppress nested regeneration requests. Keep that dependency caveat
explicit. If same-trace results are substantial, follow with an actual
bounded optimizer run that re-generates the dependent misses; otherwise
do not choose any replacement from this model.
