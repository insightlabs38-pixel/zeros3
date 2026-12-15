# LR914: distinguish signed PUT time from whole-process CPU

Used the exact two LR912 binaries. Four alternating-order
fresh signed pairs per shape; all 32 exact bytes, chunk counts,
and physical fixtures matched. Process CPU includes hashing
the fixture, verification and signed readback, not just PUT.

| Input | PUT wall, stock → direct | Process CPU, stock → direct | CPU wins |
|---|---:|---:|---:|
| ext4 raw | 306 → 265 ms | 1,438 → 1,476 ms | 2/4 |
| SquashFS raw | 279 → 233 ms | 1,473 → 1,251 ms | 4/4 |
| SQLite sparse raw | 37.9 → 34.3 ms | 134.5 → 125.5 ms | 3/4, one tie |
| ext4 gzip | 54.7 → 53.7 ms | 201 → 200 ms | inert gate |

The process metric confirms a narrower SquashFS resource win,
not a general one for raw images. Even the inert control had
some noisy pairs. Do not default based on the wall timer.
[LR915](../lr915/PLAN.md) isolates CPU of the actual ingest
splitter inside a matched signed pipeline.
