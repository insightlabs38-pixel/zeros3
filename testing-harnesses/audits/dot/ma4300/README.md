# MA4300: bounded LIST scratch, without extending FD lifetime

One pristine owner patch uses existing verified pack decode scratch
while building a single LIST response. Per-manifest descriptor
release remains unchanged. Buffers above 256 KiB combined cap are
dropped immediately; page scratch is explicitly cleared before an
error or success body write. No weakening of manifest validation,
cache admission or namespace ordering.

Verified exact signed XML on five real layouts/shapes across 13
physical segments, including maximum-sized fixture pages,
interleaving, small, delimiter and empty controls. Existing LIST
non-fill regression pass. Native ordinary/race verify packed scratch
actually reuses data, correct creation time, clearing an oversized
scratch, and no pinned FD at the writer boundary. Both Linux builds
and byte-exact patch forward/inverse passed.

[MA4292](../ma4292/README.md) measured −12–13% allocated bytes
for this factor and mixed elapsed results; this clean patch does not
incorporate the descriptor pinning factor. No S3 latency or release
claim.
