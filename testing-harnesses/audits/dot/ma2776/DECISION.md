# Exact-owner composition gate for verifier decode reuse

Use three independently built binaries: exact owner, the standalone
bounded extent read, and extent plus inspect-only decode with bounded
piece capacity. Keep every validation and zero default format change.
No decoder-only recommendation. Same frozen actual history, pinned
libarchive light control, and signed reader on real 64-byte objects.

Eight order-rotated rounds. Require all exact whole verification and
physical group digests. Demand at least another 8% history allocation
saving from combined vs the extent-only patch for both shallow/deep.
Reject if a supported whole verify or normal signed read spends >8%
more CPU/elapsed in at least six rounds vs owner or extent-only.
Signed timings include the request-handler call, not the concurrent
publication or final verify. Select only as a separate optional patch;
reapply, focused race and portability are still required after the gate.
