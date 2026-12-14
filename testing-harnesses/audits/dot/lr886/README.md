# LR886: A provisional upload's first label is not its chunk lifetime

[DOGI, FAST 2026](https://www.usenix.org/conference/fast26/presentation/kim-jeeyun)
prices prediction against an oracle and tunes granularity for prediction
errors. [SepBIT, FAST 2022](https://www.usenix.org/system/files/fast22-wang.pdf)
uses observations about block lifetime; an upload deadline is weaker
here because a chunk can gain references from another object.

Use six SHA-pinned release archives, 16 KiB member-local content
pieces, exact dedup, and a single hypothetical expiry pulse:
the old release is a pending upload and the new release stays live.
Compare arrival order, first observed upload/permanent label, and
hindsight using all future live references. Use two arrival schedules,
two pack sizes and two dead-byte thresholds. For each 72 model arms,
retain exactly the permanent payloads once. The two schedules and
expiry policies are synthetic; there is no ZeroS3 CDC, compression,
publication, latency or real disk measurement in this lab.

At 1 MiB packs and 60% dead cutoff, mixed arrival gave:

| Family | After expiry: arrival / first label / hindsight | Rewrite: arrival / first label / hindsight |
| --- | ---: | ---: |
| curl | 32.99 / 24.12 / 22.96 MB | 1.65 / 2.82 / 0 MB |
| libarchive | 32.33 / 30.27 / 26.89 MB | 0.43 / 0.80 / 0 MB |
| CMake holdout | 58.83 / 58.83 / 58.75 MB | 0 / 0 / 0 MB |

First-label placement decreased residual blocks in 10 of 12 mixed
scenarios, but increased keep-byte rewrite in five. With old-first
arrival, its benefit was mostly negligible. Shared retained payload
was 7.26/18.10/57.37 MB on curl/libarchive/CMake; early pending writes
did not reveal which bytes would later be shared. A no-rewrite
hindsight arm is not an achievable predictor or a general optimum.
Do not add a persistent expiration label or claim pack savings from
journal batching. The next native witness is bytes written to free
space when expired and live shared pieces already occupy sealed packs.

Reproduce with `python3 lr886/packing.py .`; the curl rows replayed
byte-for-byte after switching archive extraction to streaming.
