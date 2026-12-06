# LR72 complete: exact historical boundary reuse
**PARTIAL. Keep the lab; no engine promotion.** Preferred source remains MA119 on closed DF43. See [literature](LITERATURE.md), [frozen method](METHOD.md) and [reproduction](REPRODUCE.md).

| Policy versus typed 4 KiB | Fit history / survivor | Held history / survivor | Result |
| --- | ---: | ---: | --- |
| Locked exact prior | −0.150% / +0.026% | −0.005% / +0.003% | Same cold read footprint; more planning |
| Simple 1 KiB minimum | −1.630% / −3.506% | −0.314% / −0.598% | All 11 pass forward-read gate; none reach 3% history |
| Simple 2 KiB minimum | −1.731% / −4.996% | −1.839% / −2.284% | 4/11 fail forward-read gate; worst cold p95 +14.7% |
| Weighted exact prior | +0.506% / −0.396% | Only two initial holdout histories | Anchor hits were not actual reusable records |

Fit is Roslyn, FSharp, ILRepack and Json.NET. Held is Linux x64 Linq, Net.Http and CoreLib, plus Windows x64 and Linux arm64 Linq/Net.Http. Numbers are equal-weight family geometric ratios of exact V1 wire bytes. Raw tables also report allocated filesystem bytes. The admissible typed-8K/fixed-4K alternatives are checked separately in final-pareto.tsv; 1 KiB passes that stronger forward test on four of seven held histories and still qualifies on none. Do not mix the two baselines.

The unchanged Roslyn control appended zero records with stock. Naive payload, typed and weighted prior appended 138, 69 and 84 despite equal whole-file content. Locking compatible stock intervals and reusing actual prior cuts on equal source SHA restored zero. Typed planners kept the unrelated control at zero previous component reuse and exactly stock bytes. The raw-only planner nevertheless offered ten speculative anchors and at most about 1.98 GB of comparison spans on one ~5 MiB normalized input. That is offered byte length, not bytes the CPU necessarily examined. The retained bounded refinement caps the offered work at 8× normalized payload plus at most one maximum-frame comparison.

156 pack configurations, 416 history restores plus 156 independently assembled newest-only restores and 14,976 authenticated normalized 4 KiB windows checked exactly. Scoped race includes three actual V1 layouts and unchanged/shifted/changed-reference controls. Vet passed. The latest-only pack keeps the emitted component layout but is independently materialized. Point reads start after catalog open and measure fetched record bytes and requests, not HTTP latency or bytes at original DLL offsets. The archive pack/catalog is a lab harness; production format, branch source and defaults are unchanged.
