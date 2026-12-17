# LR1134: proof coalescing under hard per-response and request budgets

Inputs are the same ordinary/race-verified physical intervals from
MA4606. The exact dynamic program minimizes GET count, then fetched
bytes, subject to each response's maximum size and a global *extra*
helper-byte budget. Touching proof boundaries remain available as cuts.
No network, heap, cache or latency metric is inferred. Compare with
the unconstrained wave estimates in LR1132, which can price almost a
whole-stripe read for a scatter layout.

At a 128 KiB per-response cap and 256 helper bytes allowed across
eight helpers, the cohort models 16 requests at 1,310,336 bytes.
At 256 KiB it models eight at 1,310,464, matching MA4606's one-window
geometry. With a 64 KiB cap no extra bytes are needed for 24 requests.
Scatter stays at 96 up to a 256 KiB extra-byte budget in this trace.
These controls explicitly reject paying near-stripe bytes to save
requests before a paced and bandwidth-limited measurement.

Reproduce with `node capped.js ../lr1132/native-spans.json`.
The planner matched exhaustive partition search on 8,192 deterministic
cases, including overlap, touching, nonuniform lengths and no legal
response plan. For a serving prototype, keep a cap on concurrent bytes
in addition to the per-response bound; check cancellation and exact
per-output proof before permitting writes or persistence.

Primary framing: [DRBoost, FAST '26](https://www.usenix.org/conference/fast26/presentation/niu)
and [LESS, FAST '26](https://www.usenix.org/conference/fast26/presentation/cheng)
motivate measuring I/O requests and bytes separately. [WiseCode, OSDI
'26](https://www.usenix.org/conference/osdi26/presentation/cai) changes
coding geometry for wide stripes; that is a separate problem and
its results do not transfer to this unchanged ZeroS3 layout.
