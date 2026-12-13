# MA2593: request destination identity without the ordered chunk list

On the native point replication path, destination identity and
authority hint requests decode the full ordered chunk list but
never consult it. Preserve the source/full view, authoritativeness,
bounded component/base hints, observed identity and commit
preconditions. A signed optional query selects the smaller view;
legacy peers that ignore it can still return the full descriptor.
No new routes or request sequencing, and no retry policy change.
Qualify on signed native authority, 1/65 MiB descriptor wire sizes,
and existing destination-change controls before keeping the patch.

Seven focused groups and four race groups passed (candidate blob
`6ca75dc942eccd2050228fccfcdd7c745fc3b171`). Signed response size
fell from 2,010 to 337 bytes at 1 MiB / 18 refs and 103,323 to 338
bytes at 65 MiB / 1,106 refs. Median request-level allocations
at 65 MiB fell 614,240 to 184,760 B; median local signed roundtrip
was 1.07/1.26 -> 0.41 ms, split across five interleaved rounds.
These are descriptor RPC metrics, not whole-transfer results.
The actual authoritative base hints, complete ordinary descriptor
and both missing/racing destination controls remained correct.
An optional client request also accepted a simulated legacy full
response. No change to committed object data or preconditions.
