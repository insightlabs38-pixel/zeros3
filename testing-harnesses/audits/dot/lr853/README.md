# LR853 · Exact graph-root cancellation and the metadata it must keep

[TVA (PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p2536-li.pdf)
separates temporal version metadata from property values and reuses
prior traversal state. [POEGA (OSDI 2026)](https://www.usenix.org/conference/osdi26/presentation/zhang-yunmo)
shows a different time/space tradeoff under simultaneous snapshots:
compacting versioned state can matter even if work per pass rises.
Neither result by itself licenses changing the ZeroS3 format.

In 3,840 synthetic history pairs, removing equal immutable-prefix
terms gave exact net digest and UUID counts, while keeping the report's
original term count. Pruning the front offered almost no shared prefix.
A zero-net UUID can still have an auxiliary UUID-to-digest hint, so
equal arithmetic alone isn't enough for the representation lane.

Test both directions independently: MA3105 measures cancellation only
outside representation processing; MA3106 streams the existing checked
root projection from persisted rows but emits all terms and hints.
