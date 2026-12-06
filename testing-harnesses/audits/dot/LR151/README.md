# LR151: Bound committed locator replay without full-map writes per slab

**PROMISING; no universal checkpoint cadence.** Bind an immutable
checksummed locator map to its generation, byte offset and preceding
chain hash. Replay only the exact committed suffix and require the
current tail proof. Four accessible 2026 [primary works](SOURCES.md)
separate immutable base, publication and replay responsibilities.

126 initial and 360 matched-parser reopen samples on five generated
histories, with exact locator and generation checks. A repeat adds
worst suffix envelopes at every generation; do not judge cadences
using a final generation that happens to land on its boundary.
Wrong checkpoint SHA, shifted byte offset or incorrect chain seed
fails closed. Old log files remain allocated in this experiment.

| 32-commit vs half-map byte guard | Worst tail bytes, fixed → guard | Checkpoint write budget, fixed → guard |
|---|---:|---:|
| 8,192 steady churn | 124,372 → 176,780 | 7.06 → 4.77 MB |
| 4,096 burst churn | 181,612 → 85,020 | 1.99 → 3.83 MB |
| 8,192 burst churn | 182,692 → 169,476 | 5.98 → 5.13 MB |

In the 8,192 steady case, unbounded replay reads 2.48 MB across 710
records. The byte guard reads 0.44 MB including the base and final
19 deltas. That is still 1.23× a matched preallocated flat reader
in the timing panel, vs 7.21× for unbounded replay. The same parser
control matters: allocation strategy alone can make checkpoints
appear faster than flat reopen. Median timings are not service SLAs.

The burst-small history shows the real tradeoff: a bound can reduce
worst replay while almost doubling checkpoint bytes. Compare latency
budget and metadata write cost; do not tune from the last sample.
Checkpoint digest, first record and final pointer checks remain exact.

Next MA233: install a fresh immutable base and new log together,
reopen after interruptions, and make old-prefix retirement a separate
step after durable activation. No engine integration or cleanup yet.
