# MA2850: signature column reduced native serial publication work

Eighteen real V2 runs started with 4,096 sealed files and published
the same 96 prepared stages: 72 additions plus 24 exact repeats.
The inventory and all files were byte-identical, the earlier
snapshot kept its original length, deep verification passed after
reopen, and 144 signed ranges matched. Timed publication included
the original stage verification, rename, directory sync and locator
updates, but not building the stages or serving HTTP.

| Paired arm vs stock | CPU | Wall | Allocated bytes |
|---|---:|---:|---:|
| Identical-path placebo | 1.018× | 1.021× | 1.000× |
| Signature column | 0.645× | 0.599× | 1.028× |

The column won CPU and wall in all six pairs. Absolute median wall
was 5.23 ms vs 2.99 ms per 96-stage burst. This is actual local
publication of tiny sealed files, not generic PUT latency, incoming
body cost, or a cross-host throughput claim.

**Hold the tested derivative:** serial publication does not exercise
the sibling lifetime issue in [MA2851](../ma2851/PLAN.md). Correct
that issue before considering an independent clean patch.
[Paired results](raw/summary.json).
