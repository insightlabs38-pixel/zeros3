# MA1287: upload source reuse can shift local I/O rather than remove it

Actual signed 15,744,224-byte pack offloads on ext4, separate origin,
four interleaved pairs per cohort. The test verified local page
residency, wire counts, whole-object readback and exact signed ranges
in all 24 cells. The compared changes stop at upload capture
(MA1257); both still build their sidecar late from the file.

| Starting condition | Stock: process-accounted local bytes | MA1257: process-accounted local bytes |
|---|---|---|
| 3,844 pages resident | None | None |
| 0 pages resident; naturally stay warm after prep | 15,745,024 prep only | 15,745,024 prep only |
| 0 pages initially and forced back to 0 after prep | 15,745,024 prep + 15,745,024 send | 15,745,024 prep + 15,745,024 publication |

Every repeat produced the same phase byte counts. MA1257 halves
the upload source's logical bytes, but did not reduce this end-to-end
storage metric. In the artificial eviction case it moved the second
read from sending to sidecar construction. This is process-accounted
storage-layer data, not device instrumentation. Do not generalize
forced cache loss or the timings to default operation.

MA1284's first fixture labeled cold and evicted lanes without obtaining
cache contrast: all pages stayed resident. The corrected runner uses
an explicit ext filesystem directory, syncs the owned test file, and
requires observable cache state before interpreting a lane. Its
earlier invalid comparison is preserved separately.
