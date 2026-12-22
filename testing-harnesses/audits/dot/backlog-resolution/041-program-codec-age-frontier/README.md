# DF127 age-aware program-codec frontier

**Measured tradeoff, no new default.** Pinned DF127 `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. Native code already excludes LZRC frame recodes for the explicit hot/warm tiers and uses whole/sparse read weights in its ZW3 recoder. Actual age- or observed-read-demand-dependent recoding is not implemented as a new policy. This lab probes that remaining decision without changing the codec or proof.

One actual Go source-file history, one controlled edit of actual installed jQuery UI source, and one controlled residual-heavy perturbation of the real Go target. Same native windowed ZW3 matched program and segment geometry (1 MiB windows, 128 KiB segments). Compare original fast program, existing archive (0/0), mixed (whole 1/sparse 20), and higher-price (10/400) recodes. For each arm, per-record full decode plus 96 identical random 4 KiB range decodes, all compared byte-for-byte against source target; three rotated rounds. This is local exact codec readback, not the entire DF127 signed serving path, and encoded envelope bytes omit physical packing/retention effects.

| family / arm | envelope bytes | LZRC segments | median whole ms | median 96 ranges ms |
|---|---:|---:|---:|---:|
| real Go fast | 47,840 | 0/43 | 11.21 | 91.71 |
| real Go archive | 44,742 | 30/43 | 15.45 | 114.61 |
| real Go mixed | 45,183 | 15/43 | 13.35 | 118.79 |
| real Go higher price | 47,840 | 0/43 | 11.34 | 91.66 |
| edited JS fast | 821 | 0/5 | 0.86 | 42.79 |
| edited JS archive | 758 | 4/5 | 1.04 | 42.77 |
| edited JS mixed | 821 | 0/5 | 1.05 | 43.47 |
| residual Go fast | 414,413 | 0/43 | 14.14 | 86.08 |
| residual Go archive | 405,750 | 26/43 | 19.33 | 201.52 |
| residual Go mixed | 407,445 | 12/43 | 15.30 | 176.41 |
| residual Go higher price | 414,413 | 0/43 | 11.44 | 85.04 |

Archive real Go saves 3,098 envelope bytes (6.48%) at a ~25% repeated random-range time premium. Residual Go saves 8,663 B (2.09%) at ~2.34x range time; existing mixed chooses 6,968 B savings with ~2.05x range time. Edited JS is only 63 B difference; do not infer a representative multi-release JS result from one controlled edit. Whole timing is noisier than range batches; no signed p95/p99 claim.

## Research implications

- [HotRAP, ATC 2025](https://www.usenix.org/conference/atc25/presentation/qiu) (§3): uses bounded disk-backed access history and separate fine-grained promotion paths. This motivates bounded demand observations rather than assuming age predicts demand. A ZeroS3 version would need a resource-priced sample, not an unbounded record for every read.
- [Tiered Memory Management Beyond Hotness, OSDI 2025](https://www.usenix.org/conference/osdi25/presentation/liu) (§3, §5.2): distinguish impact from access count and suppress costly migrations when slower placement is not the bottleneck. Analogously, sample codec-induced CPU/wall effects by whole/range shape, not merely request counts. Their memory-system metric and reported gains cannot be transferred to ZeroS3 without validation.
- [HATS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/ren) (§4.4, §5): separates background-work rate from urgent lower-level progress and retains a minimum service policy. A ZeroS3 recode scheduler should retain bounded background work and nonstarvation while monitoring foreground tail latency.

The next concrete experiment should measure version-age cohorts and read mix from real traces, then price actual physical envelope savings (including pack/piece rounding), migration rewrite/verification cost and demand-weighted decode time. Use hysteresis plus a budget; start with existing tier policies and compare against no migration. Do not recode every old object or change verification. Separate DF127's suggested encoder-budget and fresh-verification contracts remain out of this performance experiment.

Reproduce by compiling the pinned root file with code/zeros3_backlog_program_codec_test.go and setting ZEROS3_BACKLOG_WHOLE_CORPUS to the recorded actual Go source pair; public installed JS path and hashes in raw/corpus.sha256. No native patch is proposed.
