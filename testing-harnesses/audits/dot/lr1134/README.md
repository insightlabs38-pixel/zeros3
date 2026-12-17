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

## Paced follow-up

[MA4640](../ma4640/README.md) held eight worker slots and actual signed
request/byte counts fixed per strategy. With the scattered trace,
a broad request trades 7,079,168 extra helper bytes for up to eleven
fewer nominal latency waves. A simple additive estimate at 12 ms
puts its crossover around 51 MiB/s, before CPU and transport effects;
the 8 and 128 MiB/s shaped runs showed the corresponding reversal.
This is evidence against trying to infer a global optimal gap from
latency alone, not calibration of a production estimator.
