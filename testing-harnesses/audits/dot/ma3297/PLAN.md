# MA3297: A second store should not probe the first store's config

The process-wide remoteBodyCount makes all manifest and deep-read
planners enter their remote branch if any isolated store has a
stub. When another store has no cached client, querying its
adaptive read-ahead window eagerly opens REMOTE.json even though
the default window is correct before any completed link sample.

Price the narrow alternative: read read-ahead size from an already
existing client, otherwise use the same configured default. Keep
remoteStoreFor in remote plan flush and demand reads. Measure
actual missing-config opens with two simultaneously live stores,
signed local ranges and whole responses, and deep integrity.
Check cold recovery of an actual stub-backed peer and adaptive
warm-window parity separately. Do not introduce a second pack
registry, cross-store cache, new persistent state or format.
