# MA1432: test dead-only retry after an explicitly capped stage fails

In ordinary GC+repack (not tier reassignment or reconstruction layout), the scratch candidate handles an initial stage-budget failure only when no pack was published and no damaged holder was skipped. It cancels unswapped retirement reservations for the deferred live rewrites and retries the existing carry path on the independent dead selection. Normal pin, late-carry, proof, swap and retirement rules remain in place.

Reuse MA1431's stock controls. Require the 16 KiB combined call to match stock's manually separate GC-only space reclaim, and require a later raw-only call to keep deferring under the same cap. Count actual 512-byte stat blocks of pack files as well as engine net bytes. Inject an ordinary revival of one 8 KiB input at the existing post-carry boundary and prove its exact live bytes after restart. This is a test-only candidate; no product defaults or filesystem limits are changed.
