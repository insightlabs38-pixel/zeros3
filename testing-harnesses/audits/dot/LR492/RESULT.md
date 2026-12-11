# LR492: real release bytes confirm an early-burst tradeoff, not a new default

DF71/72 stock engine. 49,664 exact signed 4 KiB responses across curl and nginx+jq archive members, at half LR490's scheduled rate. Every run passed deep verification. All maintenance arms did identical work within each cohort: curl wrote 5 packs/retired 16 and reclaimed 6.65 MB net; nginx+jq wrote 4/retired 11 and reclaimed 5.64 MB net (pack-file bytes, not device allocation).

| Cohort | Arm | First-burst p99 | All-burst p99 | Pass wall |
|---|---|---:|---:|---:|
| curl | no maintenance | 3.93 ms | 39.81 ms | — |
| curl | unpaced, 2 workers | 11.63 ms | 62.23 ms | 178 ms |
| curl | 50% duty, 2 workers | 6.00 ms | 39.72 ms | 343 ms |
| curl | unpaced, 1 worker | 3.16 ms | 63.70 ms | 239 ms |
| nginx+jq | no maintenance | 2.17 ms | 3.96 ms | — |
| nginx+jq | unpaced, 2 workers | 11.72 ms | 4.59 ms | 124 ms |
| nginx+jq | 50% duty, 2 workers | 6.15 ms | 4.60 ms | 216 ms |
| nginx+jq | unpaced, 1 worker | 3.56 ms | 9.15 ms | 153 ms |

Medians of four per-run p99s from scheduled arrival time, including queue lag. A single worker improved first-burst p99 in 4/4 curl and 3/4 nginx+jq pairs, at 34% and 24% longer maintenance drain respectively. It did not reliably improve whole-trace tails, particularly nginx+jq. Curl's no-maintenance baseline still had 411/6,208 requests over 15 ms, precluding a whole-trace recommendation. Duty pacing saved less early latency than one worker in the medians and took substantially longer.

Keep existing defaults. It is reasonable to test the existing worker cap for a CPU-constrained deployment that specifically cares about the first burst, while measuring drain progress. The next discriminating test separates handler service time from scheduled-arrival backlog and tests more CPU headroom before attributing the effect to the kernel, disk, or Go scheduler. See [method and pinned inputs](METHOD.md) and [paired metrics](summary.log).

Configuration note: the `serve` CLI caps maintenance workers at half of Go's scheduler limit by default, rounded down with a floor of one. This two-thread experiment explicitly overrode worker counts. The one-worker arm is the existing CLI default at two threads; the two-worker arm is a deliberate override, not a proposed default to replace.
