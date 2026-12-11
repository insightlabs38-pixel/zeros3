# MA1178: reuse copy scratch only within one serial applied move

The real CLI mover allocates a fresh 1 MiB buffer for every verified copy
in a serial batch. Comparator borrows one lazy buffer for the batch; no
pool, no cache lifetime beyond the call, and no change to source/target
verification, bytes written, syncs, publication order or adoption.
Pair one-pack and many-small-pack clones of a native store, exact output
pack identities and signed reads after reopen, and an already-moved
retry. Measure allocation independently of plan-only MA1176 and of
filesystem latency; preserve the real movement path and its receipts.
