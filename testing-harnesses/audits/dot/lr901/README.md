# LR901: Density guards do not clear ordinary-stream controls

Selector probes four 16-byte samples, then routes to LR900's
proved periodic scan only when one or two samples are constant.
Both preserve final boundary digests on nine corpora across
37 B, 4 KiB, 32 KiB and full arrival. Both lanes passed. The extra
external holdout is [Chinook v1.4.5](https://github.com/lerocha/chinook-database/tree/4a944a942426e1f3263fe539155fb7ef92b04b4a);
the generated SQLite control now alternates 8 KiB pages with
zero-filled and deterministic nonzero blobs.

Ratios of median guard time to the average of duplicate stock
medians, three runs per arm (below one is faster):

| Input | Any / two, bulk | Any / two, fragmented 4 KiB |
|---|---:|---:|
| Random | 1.08 / 1.10 | 1.09 / 1.17 |
| Original curl tar | 1.07 / 0.99 | 1.04 / 1.08 |
| Go executable | 0.95 / 0.96 | 1.00 / 0.96 |
| Chinook sample | 0.99 / 0.95 | 1.07 / 1.12 |
| Shifted mixed runs | 0.57 / 0.67 | 0.56 / 0.63 |
| Alternating SQLite blobs | 0.62 / 0.62 | 0.72 / 0.71 |

**Hold both guards.** Neither carries the positive synthetic
storage-control result without charging ordinary fragmented data.
The exact arithmetic stays useful as a research asset. No default,
format, storage savings or native ingest speedup follows from
these scan receipts. MA3303 independently prices exact digest
reuse rather than another change to boundary scanning.

[Normal](receipts/focus.log) · [Race](receipts/race.log) ·
[324 timings](receipts/bench.log) · [Medians](receipts/medians.tsv).
Paths redacted. Reproduce with `bash lr901/run.sh`.
