# MA4290: test packed 32-bit derived offsets in immutable virtual components

LR1038 establishes exact offset lookup and boundaries, not latency.
Use two absolute offsets per existing 64-bit index word for validated
descriptors with at least 32 refs and a maximum endpoint below 4 GiB.
No additional slice/header per descriptor. Keep small, very large
and unvalidated layouts dense. Do not encode a new format or change
authenticated per-ref digest/length entries.

Compare every packed/dense seek on ordinary and >4 GiB logical layouts,
including end of file, varied ref sizes, and coalesced reads. Also build
a real virtual component of many authenticated refs reusing a few
existing loose or sealed CAS chunks. Verify original descriptor bytes,
range bytes, source demand and planner offsets. Compare stable
packed/dense microbenchmark and direct range CPU allocations at two
read shapes. Weigh actual root-cache memory before a default mandate.
