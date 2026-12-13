# MA2543: avoid an empty whole-object issue ledger

The official DF87 whole-object pass currently allocates a slice per
manifest even in clean verification. Compare an eagerly allocated
ledger, the same exact array initialized on the first actual issue,
and a sparse ordered variant on controlled 120,000-root cases. Preserve
exact issue ordering and category values across both proof phases.
The test isolates report storage, not root walk, chunk proofs or disk
access. Any native candidate must preserve exact fail-closed behavior
and concurrent issue reporting; a separate phase handles that.

Result: all 48 arms preserved exact issue order. First-issue allocation
discarded the unused ~2.88 MB in the healthy 120,000-root case and
retained the stock layout on error. Sparse sorting helped rare/sparse
errors but allocated more at 18,000 issues and had unstable dense wall
times. Prefer localized first-issue initialization; test actual store
proof overhead and concurrent corruption ordering separately (MA2544).
