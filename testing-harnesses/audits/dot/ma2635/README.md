# MA2635: read-only settlement of a lost namespace commit reply

Once publication may have started, do not replace the
original per-key plan with one based on fresh state. Reuse a
single destination description batch and the original intended
bytes and metadata. For a previously live destination, also
require evidence that its publication advanced. A peer lacking
a reliable distinguishable version yields an unresolved result.
Pre-commit transfer and planning fallback are unchanged.

This experiment deliberately makes an undelivered commit with
an ambiguous response report unresolved instead of retrying.
It does not prove which writer produced an observed matching
object or recover the original operation receipt. It keeps the
existing conforming-server 413 boundary for a rejected
envelope and does not change S3 semantics or add a storage
format. Compare the actual replay result before adopting.

Six focused checks over two repeats, the pre-commit fallback
owner check, and three race checks passed. Completed native
batches no longer issue four redundant point POSTs; the later
writer remains current and the other five objects are exact.
A malformed envelope or one mismatched acknowledgement is
settled from exact destination rows without duplicate history.
A batch that was never dispatched leaves four unresolved and
the following window still succeeds. An unchanged old object
with the same bytes is not accepted as a completed write.
Do not treat the read-only result as proof which writer won;
the conservative no-auto-retry trade remains explicit.
