# DF82/83 pack staging handoff
Immutable base: 0796cc9ed88035b0f0ab2eb330faddd6a65dd936; engine 649a7525f33c60466fbab33a24e5dac106814c97. No format, option, or verification changes.

| Standalone patch | Measured effect and limits | Qualification |
|---|---|---|
| [MA2293: drop redundant staged input](https://github.com/insightlabs38-pixel/zeros3/tree/626b50294a6c6283c5011e27b40bb0f7c4968157/testing-harnesses/audits/dot/ma2293) | 1.0–1.6 MiB less live heap at the first GC-instrumented compressed checkpoint on release TARs; raw unchanged. Not RSS. | Six focused, five race, three four-worker pipeline recovery cases, Linux amd64/arm64. |
| [MA2291: stream exact sample ordinals](https://github.com/insightlabs38-pixel/zeros3/tree/4158e492f68debbfec3ead74c19bdf1539a27a00/testing-harnesses/audits/dot/ma2291) | 10.5% less mixed planner allocation; similar process CPU. Preserves the full attempted read sequence, including errors, and exact context. | Nine focused, six race, Linux amd64/arm64; same per-kind producer identity. |
| [MA2286: lazy independent DEFLATE](https://github.com/insightlabs38-pixel/zeros3/tree/39ab85d36c2b35d4c494d99b65bd6626f8bbdaba/testing-harnesses/audits/dot/ma2286) | Whole small/preset repack allocated 10% less; no consistent gain for mixed input. Same results and cold sizing guarantee. | Nine focused, six race, Linux amd64/arm64. O/P analysis cache key turnover is expected. |

All qualification receipts are on audit/dot. The three patches are separate candidates, not a measured combined result. They all touch the generated producer source block; when combining/rebasing, apply just the implementation changes and regenerate the producer source/sums on the target, then run focused/race/pack-exact checks. Do not resolve the generated stamp using one patch's old value. MA2297 measures the interaction separately.

Keep [MA2294 sparse COVER](https://github.com/insightlabs38-pixel/zeros3/tree/aae4e076a0bbf0c257f56f4d254ec82aeaf02068/testing-harnesses/audits/dot/ma2294) experimental: 44–45% lower JSON context allocation without retained scratch; mixed CPU and whole repack need validation. MA2290's per-owner reusable table trades lower traffic for 4 MiB of retained heap. LR706's smaller 256 KiB native span demand is a separate read-side tradeoff and does not change the defaults.

**Bundle now verified:** [MA2302 aggregate patch and receipts](ma2302/README.md). Twelve focused checks, eight race checks, three four-worker recovery cases, and both Linux builds passed. The [interaction experiment](ma2297/README.md) measured ~12% less allocation for the small store and 1–2% less for two mixed stores.
