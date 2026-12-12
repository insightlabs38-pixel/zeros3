# MA1869: Qualify ordinary deep Verify with private buffers and smaller headers

Standalone DF79 successor to MA1863. Keep both local raw and DEFLATE
verification-worker buffers, preserving the separate record and object
digest passes. The header scan now traverses the index's already
validated contiguous order, skips the redundant sort, and uses up to
64 KiB for a local window. It batches nearby headers at the 32 KiB
gap; isolated headers use the existing narrow read. Remote scanning
retains its previous 256 KiB window and forward-streaming controls.

Zero-fuzz exact application, unchanged producer sums, four focused
tests, three race checks, and both Linux builds. Native checks include
small and 64 KiB raw and DEFLATE, legacy v1 as well as v2 pack headers,
serial/parallel report equality, exact signed reads, and existing
remote request-count and verification bounds. No full suite.

[MA1866](../MA1866/) and [MA1867](../MA1867/) separately measured local
header paths. Their byte counts are buffers returned to that pass,
not disk reads, and the other verification passes still read and hash
the records. This does not alter the dedicated sealed scrub verifier.
