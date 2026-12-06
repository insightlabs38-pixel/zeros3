# MA202 complete: account for physical allocations in the remote disk cache

Replace logical valid-slot counters with per-file physical receipts.
Reserve conservative block charges while writes are pending, reconcile on
a bounded cadence and at pressure/reporting, and keep invalidated bytes
charged until actually freed. Do not evict a file with a reserved write.
Invalidating an absent trailer does not create a new sparse block. Cache
entries still use the existing bytes, marker, CRC and object identity.
Whole object eviction is unchanged in purpose. This targets data-file
allocation as reported by the filesystem; it is not a cross-filesystem
guarantee about hidden metadata or device limits.

**Native ext4:** 8,392,704-byte configured cap. Stock sparse non-adjacent
slots used 10,493,952 B before invalidation, then **20,987,904 B** after
refill while reporting 8,392,704 B. The sampled receipt variant used and
reported **8,384,512 B** before invalidation and after attempted refill;
admitted 409 sparse or 511 dense slots instead of 512 logically charged
slots. This conservative admission may leave partly fitting writes
uncached. An allocation-preserving overwrite at capacity is left for a
separate test. Multiple-writer/eviction cells held below their 6,556,800 B
limit and agreed with post-sync physical allocation.

**Cost:** on 2,048 valid writes, dense 15.06→16.33 ms and sparse
23.74→25.28 ms, while saving about 0.10–0.12 MB of allocations. The
every-write receipt alternative was denser in syscalls and ran 16.94 and
32.24 ms; preserve it as a control. Before adding refresh, allocated
extent metadata could show up only after syncing; preserve that failed
check in the raw receipts rather than treating early stats as ground truth.

Selected source SHA-256: `3fd6d15c4013885cd3d73dcf3aa50c0c0e6494e9979e7be989ba9e9ea0b0a84f`.

**Qualification:** Three race iterations of native cap, concurrent
reservations, forget/close churn and restart reconciliation (2.904 s).
DF23 disk restart, corrupt/torn cache recovery and eviction passed under
race (5.745 s); the restart still used 149 disk hits and zero GETs.
Standalone build, single-file vet and exact reapplication passed.
