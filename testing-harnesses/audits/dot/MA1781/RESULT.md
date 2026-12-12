# MA1781: avoid building keys for already-ready loose CAS shards

Standalone tested patch on research/next DF79 `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. This only returns early if cached readiness is enabled and both directory levels are already marked durable for every digest. On any miss, the prior claims, mkdir operations and fsyncs are unchanged. Rename remains responsible for clearing stale bits and retrying a vanished path. No on-disk format change.

MA1779 isolated zero allocations in the ready helper versus 8–459 depending on batch. MA1780 separated the guard from the larger cold-key experiment: the guard cut ~4.2% of allocated bytes and 2,090 allocations in median warm 512-chunk full native publication, with exact byte checks after reopen; timing was noisy. This clean patch does **not** include the separate cold-key changes.

Qualification: exact zero-fuzz apply; only the producer **source** stamp recomputed, producer sums unchanged; 10 focused tests, 9 with the race detector (publication barrier, stale readiness, shared shard creation, compaction and interruption cases); Linux amd64 and arm64 builds passed.
