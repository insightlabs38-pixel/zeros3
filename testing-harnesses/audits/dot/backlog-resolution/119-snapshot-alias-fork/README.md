# F41 persistent alias forks: native snapshot and overlay lower-bound experiment

Independent DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e. The existing DF121 ordered namespace fork creates actual new destination manifests/journal entries for each key. A persistent alias might instead hold one immutable base snapshot plus sparse destination overlay entries and tombstones until divergence makes materialization worthwhile. This experiment prices the actual current path and an explicit serialized alias model. It does not add a new format or pretend to preserve every native fork observable.

Create 2,001 native source objects (2,000 actual public HDFS log lines and one authentic historical ZeroS3 source file). Capture and publish an actual native immutable snapshot of the source and record its original frame hash. Use normal authenticated loopback native namespace replication to create two distinct same-store forks; close/reopen after each actual fork, measure actual filesystem allocation. Then mutate the source independently, and mutate each destination with 20 or 200 replacements, deletes and new keys each. The source snapshot is subsequently loaded by the native reader.

| Representation | Actual logical bytes | Actual filesystem allocation |
|---|---:|---:|
| One new native immutable snapshot, 2,001 entries | 484,421 | 487,424 |
| First native complete fork increment | 661,847 | 663,552 |
| Second native complete fork increment | 661,847 | 659,456 |
| Serialized experimental fork1 alias, 40 replacements/new +20 tombstones | 10,115 | 12,288 |
| Serialized experimental fork2 alias, 400 replacements/new +200 tombstones | 99,035 | 102,400 |

The native first/second full forks together allocate 1,323,008 extra bytes beyond the already-published snapshot; an alias metadata lower-bound includes 487,424 for one snapshot plus 114,688 for two actual serialized overlays (602,112 total). This is useful metadata-only potential, not end-to-end allocated-store equivalence. Actual new values and any required native manifests/versions/journal state also cost space; the experimental overlays reference already-created native destination records, and the full-fork baseline was recorded before mutations. Do not compare these as final complete mutated store allocations. Repeating forks of the same immutable source amortizes the snapshot cost further.

Every key after overlay/tombstone construction is compared with actual current destination captures, including visible object size, ETag, content type and exact byte reads via native current or original snapshot manifest resolution. The alias model reads the original source snapshot independently of subsequent source updates. All 2,001 visible keys per destination match exactly in this test. However 1,961 and 1,601 unchanged alias entries respectively have different actual native destination manifest identities. This is a real semantic gap, not a harmless assertion to remove: current forks create new destination identity/version history, and an alias format must preserve or explicitly define virtual identities, ordering, version listing and precise retention behavior. No alias is installed as authoritative storage; original native snapshots and destination forks remain present and deeply verified.

## Disposition

Held promising architecture. The snapshot amortization and sparse overlay economics are meaningful on repeated, mostly unchanged forks. Native integration requires stable virtual destination manifests/version identities, durable split/materialization and mutation ordering, cross-snapshot liveness/GC/recovery, and exact existing namespace LIST and snapshot semantics. Measure actual whole mutated storage and alias metadata under higher divergence, including how keeping snapshot roots changes physical reclamation. Do not silently share source manifest identity or change native fork semantics. The current native ordered fork is already fast in this small local trace (~70–75ms per 2,001-key fork); the primary potential is metadata/storage, rather than an established foreground latency win.

Reproduce with Go 1.27, DF135 owner, code here and existing LogHub/source corpus pins, set ZEROS3_ALIAS119_ROOT and run TestBacklogAlias119. All actual native and modeled visible-content checks pass, with manifest identity gap explicitly recorded. No native or cumulative work.
