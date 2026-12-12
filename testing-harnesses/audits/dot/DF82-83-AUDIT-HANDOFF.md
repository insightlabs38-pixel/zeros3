# DF82/DF83 audit baseline transition
Read-only integrated baseline `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`,
engine Git blob `649a7525f33c60466fbab33a24e5dac106814c97`.
DF81 was the comparison pin for MA2249, MA2259 and MA2261; their previously
published effects do not become DF82/DF83 qualification by assumption.

The target similarity extractors, similarity root/stage writer,
remote offload planner, single-object offload proof and remote read-index
builder were text-identical across the two pins. The upstream reachability,
authority and admission changes can still affect their callers and timing.
Keep engine and changed-test blob hashes pinned for the new native receipts.

[MA2266](ma2266/README.md) is the first tested newer-pin result: exact
adaptive sparse-data processing on valid SQLite histories. Requalification
of the separate exact similarity paths and combined remote proof variants
uses the newer caller and graph tests rather than changing another branch.

- [MA2267](ma2267/README.md): one qualified DF82/DF83 patch for the two
  exact streaming and in-memory paths. It excludes all sparse heuristics.
  Nine focused and six race checks include the relevant upstream graph and
  preset first-coding coverage; both Linux builds passed.
- [MA2268](ma2268/README.md): bounded 4 MiB singletons, small aligned groups,
  and raw byte views rebased on the integrated pin; exact 192 signed
  ranges, native histories, relevant graph checks, race and both builds.
  This is not a new timing or peak-memory measurement.
- [MA2272](ma2272/README.md): skip only exact repeated manifest identities
  after sorting during full exclusive similarity rebuilds. Rolling snapshots
  kept all distinct roots and index bytes; refresh-path accounting is not
  altered. Independent patch against the same pin.
- [MA2275](ma2275/README.md): standalone alternative to MA2267, including
  the exact gated 256-window fast path in verified zero-heavy buffers.
  Real source images, media guards, race and Linux builds checked.
  Discovery/holdout MA2266, MA2269 and MA2271 separate sparse benefits
  from populated-source timing noise. No schema, thresholds or format knobs.
- [MA2278](ma2278/README.md): standalone deferred leaf paths for ordered
  quiet GC enumeration, after the real ext4 active-graph holdouts. Same
  ordered candidate list, mark and destructive phases. Normal lifecycle,
  race and both Linux build receipts included. Not a storage or full-pass claim.
- [MA2281](ma2281/README.md): standalone alternative to MA2278 sharing
  the lexical leaf walker with the tier census, preserving list order,
  candidate scopes, and file sizes. Both native scopes and existing
  lifecycle tests passed. [MA2280](ma2280/README.md) independently measures
  the GC-only optimization through a full quiet maintenance pass.
