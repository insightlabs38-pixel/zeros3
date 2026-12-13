# Whole verification with real default-width authority history

Start from the valid frozen 1,536 short-object pin fixture. Append
36 generations of valid pins pointing to the exact existing bytes
and pieces, via the native grouped writer, at the default 1 MiB
group target. Verify every final object and generation on reopen.
Require at least four full sealed files and full-store deep verify.

Compare stock/direct/reuse using the exact MA2766 diagnostic
generator, six order-rotated pairs. Freeze source once and time
whole Verify shallow and deep in copied stores, after open and
before receipt hashes. Require identical metrics that describe the
store, physical group byte digests and authority counts. Report
the history-heavy workload explicitly; it is not representative
of every healthy store. End-to-end allocation and CPU are the
promotion gate, not the group-only synthetic percentage.
