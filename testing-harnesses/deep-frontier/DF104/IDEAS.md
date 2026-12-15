# DF104 ideas (future research only)

- Suffix replay with retained history. Under the byte-debt trigger, reopen work is bounded by the suffix, but each key
  the suffix touches still pays a first-touch merge: a table get plus `decodeHistory` of every retained version
  (~5 us/key). In the 40k-key/440k-PUT profile this is `applyRecord` 55% and `histFindCK` 29% (raw/ab-debt.txt).
  An append-only history overlay would record new versions per key and defer the merge to the next checkpoint. Lookups
  and the checkpoint writer would then read two sources. This changes the namespace representation, so it needs its own
  proof that the result equals the retained-history semantics.
- Pointer-free graph nodes (D82-I4, considered here and not built). `liveGraph.bodies` is a map of
  `*graphBody`, each with two slices, ~240 B per record. That is a resident memory and GC-mark cost, not a per-pass
  scan cost. The scan costs DF104 removed were steps, snapshot decode, multipart clones and manifest text. Converting
  the graph touches graph build, install, authority mark and delta together. A design would index records in an
  `rcTable` with one edge arena, and should be measured at 1M records on heap size and GC mark time.
- Incremental checkpoints. Byte-debt bounds write amplification at about one checkpoint byte per journal byte, but
  every checkpoint rewrites the whole table. When the table is much larger than the debt floor, a leveled or delta
  checkpoint (a base table plus a bounded run of key-sorted deltas, merged on a ratio) would cut checkpoint bytes per
  journal byte below 1. Adoption then has to bind and hash several files, so it is a recovery-format question.
- Segment entry index on open. `scanSegmentFile` still grows its entry slice per record (~50 MB transient at 40k unit
  objects; raw/ab-shared.txt). It is shared with segment loading. An exact pre-count would need a second header pass,
  and a size estimate would need a bound. The right answer depends on the segment format's worst case, not only on the
  shared-open path.
