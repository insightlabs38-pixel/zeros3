# Hold the expiry age/reclaim hypothesis against real loose CAS
Use exact pinned curl and CMake release bytes. Model a burst of
four copies of the most recent eligible release and a protected
latest release. Create real local multipart parts and compare
seeded random versus exact oldest deletion of 128 uploads with the
same native abort and GC mechanism. Age/order and duplication are
simulated; uploaded bytes, namespace, dedup and ext4 blocks are real.
Measure last-reference chunk isolation against actual allocated loose
blocks before/delete/reopen; verify all protected parts byte for byte.
The random arm is a controlled permutation, not Go's map order.
No new lifecycle order or deadline policy is selected.
