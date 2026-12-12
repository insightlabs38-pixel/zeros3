# F29 ideas (future work only; evidence and numbers are in README)

- Lifetime-segregated placement (MFDedup/MeGA style): write records into packs by expected removal class
  (newest-kept roots, reverse deltas that prune-to-keep-last will drop, objects under delete-heavy prefixes) so a
  prune or delete leaves whole dead packs. MaxLivePercent 90 already recovers 22-38% of s4 physical at 1.5-3x
  extra maintenance writes; segregation aims for the same space with near-zero copy.
- Extent-local update path for file and block interfaces: record written extents (pwrite offsets, LBAs) at put
  time, match only those extents against the base index, store a positional patch record; whole-object CDC delta
  stays the path for object PUTs and shifting edits. Needs a read-side extent overlay with bounded chain depth.
- Bounded windowed-index reuse keyed by (base SHA-256, size, anchor params), ordered by base so a cache of two
  indexes keeps most hits; pair it with a source budget instead of FreeOSMemory after each pair.
- Cross-object priming for small and mid objects: let discovery pair objects across keys (LICENSE, package.json,
  README families) and price delta metadata at its grouped cost instead of a 4 KiB block when record groups
  are on; consider MinObject below 4 KiB only with grouped records.
- Small-store tail: seal or compact a quiet active segment on age as well as size (DF72 rule is size-only).
- Hot LZRC for roots that are read rarely (cold tier already halves u-sqlite pins), with the 256 KiB pack
  dictionary priced once per pack rather than twice.
- XLL lens: per-version journal frame (130-270 B) and ZMF4 manifest (150-230 B) both describe the same version;
  a manifest carried inside the journal frame until seal could remove one copy.
- Plan-cache budget: it is 0.8-11.8 MB here, often larger than the store; cap it relative to store size.
