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
