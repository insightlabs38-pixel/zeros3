# LR426: a small decoded-window budget pays when the trace can use it

**Evidence for a fixed 1 MiB window share on these mixed traces, not a default.** Compared 13,284 exact signed responses on one instrumented DF67/68 build with compact typed recipes and scoped root pricing. Each arm is paired within three counterbalanced rotations. GZIP/ZIP windows are real opt-in engine paths; media are generated fixtures. Deep Verify and zero-fallback checks passed. This is an ordinary build, not a race or RSS result.

| Nominal cap | Trace | Median paired CPU with 1 MiB windows / off | Median paired allocations |
|---:|---|---:|---:|
| 4 MiB | More metadata, still recurring archive windows | 0.465× | 0.777× |
| 4 MiB | More recurring archive windows | 0.352× | 0.407× |
| 4 MiB | Switch to archive-heavy midway | 0.633× | 0.696× |
| 8 MiB | More metadata, still recurring archive windows | 0.441× | 0.574× |
| 8 MiB | More recurring archive windows | 0.369× | 0.390× |
| 8 MiB | Switch to archive-heavy midway | 0.629× | 0.635× |

At 4 MiB, 1 MiB of window budget kept Parquet and root hits but cut SST hits 51→17, 15→5, and 33→11. 2 MiB erased all three kinds of metadata hits in all three traces, without an extra window hit. At 8 MiB, paying 1 MiB kept all observed metadata hits; 2 MiB still gave no extra window hits. Maximum observed combined charge was 4,613,847 B; separate engine-charged counters, not whole-process memory. Stated CPU ratios are paired medians, not p95 or CPU guarantees. A pure metadata-only control is LR428. No adaptive resizing until the cost of dropping window state is measured and an independent holdout justifies it.
