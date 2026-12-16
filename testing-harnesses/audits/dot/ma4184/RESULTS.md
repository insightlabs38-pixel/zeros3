# MA4184: full native raw-pack sampling favors the fully-live case

Same verified sealed pack per pair, identical filtered input, chooser,
payload authentication/compression and sample budget. Charge both
candidates for all indexing work; the new method tallies the live byte
sum in the existing filter. Input array cloning and sampler setup stand
outside both measurements. Ordinary times are six rotated pairs over
cache-hot local packs, not deployment or device timings.

| Actual pack, full probe | Allocation median stock→bounded | Time median | Pair wins |
|---|---:|---:|---:|
| 512 records all live | 33.9→29.0 KiB | 148→147 µs | 2/6 |
| 512 records half live | 32.2→29.3 KiB | 148→145 µs | 3/6 |
| 65,536 records all live | 541.0→28.1 KiB | 2.33→2.16 ms | 6/6 |
| 65,536 records half live | 286.5→29.6 KiB | 1.81→1.90 ms | 2/6 |

Three budgets per shape; estimates are compared bit-for-bit, sampled
bytes and errors exact. Fully-live large packs also beat stock 6/6 under
the 1KiB probe budget; the half-live case trades CPU back for space.
Do not ship the generic replacement. [MA4198](../ma4198/PLAN.md) qualifies
only large fully-live sealed raw packs and tests the proposed threshold
on both sides. It keeps the original sampler for open, small or
partially live cases. No full repack speed claim.

Normal/race agreed on all matched budget rows and four native witnesses.
