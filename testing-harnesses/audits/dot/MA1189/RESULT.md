# MA1189: oversized prefetch, not demand or verification, evicts the peer

**Decision: challenge the admission guard on same-object reuse before
selecting it.** Stock currently inserts pages from an oversized
speculative read even if those pages displace all persisted peer pages.
Tracing isolates ~260 attempted prefetch inserts and zero demand/seed
inserts on each whole scan. This is not a checksum or remote transport
change. The experiment leaves memory prefetch and disk hits enabled.

At 1 and 4 MiB, the candidate retained all 32 peer disk hits and avoided
524,288 bytes of returning read traffic for a whole scan. The repeated
oversized scan did not get worse on this peer-return pattern (stock had
evicted its own scan pages by returning to the peer). At 1 MiB it also
preserved the peer after the quarter scan. The fitted 4 MiB quarter
and idle controls were unchanged, including the 68-page repeat hit.
All 592 signed range/whole responses and all 12 deep checks passed.

The admission guard compares planned prefetch bytes with remaining
accounted room, not measured ext4 bytes. It may overprotect irrelevant
old pages or overestimate unseen pages in a partially cached range.
MA1192 tests immediate same-object rereads and a different archive
family; no default or p95 claim.
