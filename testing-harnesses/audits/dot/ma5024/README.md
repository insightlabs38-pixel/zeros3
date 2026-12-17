# MA5024: exact one-pass retirement selection helps only wide swaps

Extracted the original locked-loop slice plus its exact descriptor
layouts from pristine DF123/124. Model-only pack inventories, real
Go execution. All 360 fixture layouts passed ordinary and race:
canceled/gone entries, stale ordinals, mixed tiers, repeated IDs across
and within tiers, foreign ledger entries, and absent descriptors.
Comparing final bits (not list order) and every swapped ledger flag
matched exactly.

| Pack descriptors × candidates | Stock median | Membership scan median | Bytes/op stock → scan |
|---|---:|---:|---:|
| 64 × 16 | 3.52 µs | 4.37 µs | 64 → 1,256 |
| 256 × 16 | 9.53 µs | 12.53 µs | 64 → 1,256 |
| 4,096 × 16 | 213.5 µs | 145.8 µs | 64 → 1,256 |
| 4,096 × 32 | 410.5 µs | 142.5 µs | 192 → 2,536 |
| 16,384 × 128 | 11.55 ms | 0.640 ms | 960 → 10,472 |
| 65,536 × 256 | 109.15 ms | 2.48 ms | 1,984 → 20,456 |

Five samples per in-memory cell. The scan allocates an extra bounded
set and loses on small inventories. Its wide simulation is not a
whole-maintenance or request-latency claim. Start native qualification
only for at least 4,096 descriptors and at least 32 still-registered
carry entries, retaining the stock branch for cancellations or any
narrow case. Do not move authorization outside the locks.

Reproduce: `bash ma5024/run.sh` on the pinned owner. Bench lines
exclude the runtime's temporary package path; the complete phase
hashes and exactness are bound by accepted-phases.json.
