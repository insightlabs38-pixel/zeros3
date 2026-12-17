# MA4750: clean idle-capacity descriptor patch

Only after the exact MA4744 stock/candidate result. Drop a descriptor
at its last release if the cache is still over the configured idle
limit. Active overcommit remains explicitly allowed. Close outside
the lock and preserve retirement/rename eviction. Check 0/1/4/16
capacity, ordinary and race groups, exact producer/inverse and Linux
cross-builds. Keep the next-hot cost and do not claim an active
process FD cap or a default performance win.
