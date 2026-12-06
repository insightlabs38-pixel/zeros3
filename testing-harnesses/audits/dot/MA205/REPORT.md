# MA205 complete: exact identity hashing and bounded plan-cache codecs

Based on MA204's checked closed-DF45 carry-forward. Hash each distinct
policy/build/producer identity once, rather than hashing the same executable
seed for virtually all 256 byte values. The per-key byte kind, canonical
policy JSON, build settings and key serialization remain in the hash.

Reuse the same native BestSpeed writer and inflater, with nonblocking idle
caps of 4 writers and 8 readers. Detach them from payload and output before
releasing. Parallel occupancy gets disposable state rather than waiting.
Compared with a sync.Pool implementation, bounds remain explicit and idle
state is reusable across GC. No cache-file layout change.

**Isolated controls:** all 256 byte-kind keys ×4 policies matched for
trusted, untrusted and forced-executable identities when the producer
identity inputs were held fixed. Trusted per-cache init: **213.67→26.86 µs**
and **117,646→21,485 allocated B** (keys and sync.Pool initial A/B).
Bounded 4 KiB entry writes: **395.45→58.85 µs** and **826,264→12,568 B**;
reads **43.22→27.76 µs**. Files and decoded bodies were byte-identical at
96 B, 4 KiB and 64 KiB. Large reads did not improve wall time reliably.

**Native graph:** 24 runs/label in an ext4 multi-family fixture. Stock/
identical alias→bounded cold **187.05/182.33→161.48 ms** and
**131.02→100.86 MiB** allocated. Warm **4.78/4.71→3.65 ms** and
**4.48→3.00 MiB**. Exact graph equality against cache-off in each run.

**Upgrade cost:** The official conservative producer analyzer rebinds all
seven tracked identities for this code change. The key equivalence test
fixes identity inputs; it does not mean older cached keys are reused after
regeneration. A real old-binary cache produced P 0/18 and D 0/8
hit/miss on the first new pass, then P 18/0 and D 8/0, same graph
throughout. Kept the guard strict and the one-time recompute explicit.

Selected source SHA-256: `a395574442d3954b397fd5ece0f5da04362292c63d3b804d31529a5524578ea6`.

**Qualification:** bounded parallel pool use and short-read reset, DF24
exact/parameter/damage/restart, and DF45 producer guard and producer-aware
upgrade/invalidation all passed under race (85.216 s). Official scoped
regeneration changed the table only. Standalone, single-file vet and exact
patch reapplication passed.
