# MA3533: grouped expiry through actual process cuts
Six actual child process terminations per normal and race lane:
three boundaries in each of v1 and J2. Before the second group
write, reopen saw the first 16 expiries. After its confirmed sync,
reopen saw 32. After the complete write but before sync, this
host also recovered 32. Do not infer power-loss durability from
this unconfirmed-write result: SIGKILL does not drop page cache.

Every reopened count matched signed ListMultipartUploads, and
all UTC-boundary, different-prefix and different-bucket controls
remained. Retry converged to exactly 33 expired and no other
sessions affected. This is separate from MA3528's clean rollback
on injected error and MA3530's explicit cancellation boundary.
