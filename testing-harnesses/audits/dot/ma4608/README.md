# MA4608: size admission before batch materialization

The file-backed signed batch prototype materialized 36,420,267 source
bytes across an exact 384-manifest replay with seven fallbacks.
Checking size on the already-open file descriptor before bounded
materialization reduced that counter to 1,859,687 bytes (-94.9%),
without changing the 19 requests, seven fallbacks, or output proofs.
Ordinary and race logs report identical counters.

The metric excludes point fallback bytes, which are still fetched.
It is logical batch-source read volume, not measured device I/O or
a throughput claim. Packed-backed rows retain the point path. This
is test-only; deployment would need actual packed-hit and mixed-batch
controls, per-request allocation limits, and unchanged verified replies.
