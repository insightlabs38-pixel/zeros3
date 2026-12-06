# MA155 follow-ups

- Selector phases reread the same data: 0.88 of 1.47 MB for logs, 0.16 of
  0.25 MB for small records, 2.64 of 4.92 MB wide mixed. These are logical
  bytes crossing an in-memory stand-in reader, not physical or network
  transfers. Record errors were not reused (one digest failed twice).
  A future change would need actual packed source data, a bounded cache,
  an unchanged final read/verification, and clear treatment of transient
  failures. Do not infer the measured allocation goes away with a cache.
- Profiling scope for the next literature lap: COVER training allocates
  two dense 16-bit tables of 2^22 elements above the 32 KiB budget even
  when there are few input records. Compact exact representations, not
  changing selection, should be tested against approximate acceleration.
- Native scorer buffers can keep a high-water capacity through one
  selection; long-term pooling or cached immutable dictionaries are not
  implied. A bounded memory study should record live heap as well as
  cumulative allocation.
