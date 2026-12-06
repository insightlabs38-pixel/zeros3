# MA184: lease native ingest buffers only when needed
**Selected audit patch.** No eager data buffers at pipeline creation. The one producer takes a returned buffer first; it acquires a fresh lease only when none is available, then waits rather than exceeding the existing six-buffer cap. All leases remain in MA182's explicit ownership ledger until every worker joins. No changes to workers, request admission, cut order, whole SHA/MD5, or storage paths.

| Signed 40 MiB PUT, warmed ext4 | P2 median span before → after | P4 median span before → after |
|---|---:|---:|
| One client | 174.41 → 174.93 ms | 152.83 → 153.80 ms |
| Four simultaneous clients | 508.05 → 515.60 ms | 290.53 → 293.91 ms |

20 samples per P2 cell and 12 per P4 cell, paired independent binaries with alternating order. The initially higher P2 median was not durable across additional runs. Manifests and signed readback stayed exact. The median costs are within 1.5%; this is a memory-startup improvement and not a universal latency claim. LR120 separately measured 27 → 13.1 MiB of held buffers under fragmented input with a six-pipeline lab; dense inputs can still reach the same hard cap.

Native tests directly show no initial buffer reservation, exact reuse of an earlier released buffer at the cap, and cleared ownership after joining. Cancellation, failed reader/sink, signed concurrent PUTs, and existing multipart checks passed. Standalone build, vet, race tests, and exact patch reapplication also passed.
