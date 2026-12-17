# MA4772: one-stamp idle FD bound on DF123's atomic marker

Fresh current-owner patch, not the older MA4750 stamp. Trim only
at zero references while the cache is over its idle target, marking
the descriptor dead atomically under the cache mutex and closing
outside it. The DF123 LIST holder's evicted-inode refresh remains
unchanged. Validate real final-reference behavior, signed LIST
and manifest error paths, directory replay, ordinary/race and
retire-all, both Linux artifacts and exact inverse. Active overcommit
and the next-hot reopen tradeoff remain as documented in MA4766.
