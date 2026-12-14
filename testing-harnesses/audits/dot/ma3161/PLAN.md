# MA3161 — seal the worker-local physical scrub proof buffers

After standalone MA3152 passes, qualify the drop-in production change on
the exact DF95/96 owner. One worker reuses its own raw/decode buffers,
up to 512 KiB held while processing jobs; only the scrub path uses them.
Keep authenticated origin reads, uncached body verification, offsets,
body and record hashes, damaged classifications, and accept callbacks.
No shared-global pool. Only the incumbent reader and decoder algorithm
are exercised, without any remote grouping experiment.

Retest the 54 paired native allocations, signed individual/bundled
offload, exact cut/resume, targeted repair, read/reopen, producer
identity, race, exact zero-fuzz patch reapplication and both Linux
architectures. Report cumulative allocations separately from live heap,
throughput, or remote GETs. Independent of current MA3157 portfolio.
