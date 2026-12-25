# 346 — native parsed representation FIFO versus hit-bit second chance
F34-I004/F39 read cache economics. Owner DF147 exact source de6605d6d733d87d1abbf3f839be305e9b36b86d. Existing native repReadCache uses insertion FIFO and exact root signature/tickets for replacement. Test-only visited bits in three entry types, on hit set once; at native eviction clear visited one time and reinsert valid entry in existing order, preserve cost and ticket validity, stale entries never promoted. No queue appends on hits. These structs increase retained metadata (reference sizes24/32/56 B); reference cache budget is charged native entry cost, not allocator-exact equal metadata. This is ordinary CLOCK/FIFO reinsertion, NOT SIEVE or S3-FIFO. Primary literature: https://www.usenix.org/conference/nsdi24/presentation/zhang-yazhuo (SIEVE moving eviction hand keeps position rather than reinsertion; §3, https://www.usenix.org/system/files/nsdi24spring_prepub_zhang-yazhuo.pdf), https://www.pdl.cmu.edu/PDL-FTP/Storage/FIFOqueues-SOSP23_abs.shtml (S3-FIFO admission filter and three queues). These web-cache traces do not establish equivalent model/representation performance.

Actual64 controlled safetensors roots from aligned genuine ERSST source values, native PUT and catalog, verified existing representation roots. Reopen explicitly in repModePrefer with decoded window cache off. Actual384 native range reads per arm with exact input comparison and rep.rangeReads count, zero fallback; scan64 and alternating4 hot/60 scan controls. Two opposite order rotations per budget64KiB/256KiB/96MiB current default. Native charge and queue bounded in all, full native deep. Actual repeatable counters:

| budget, workload | FIFO hits/misses | second chance hits/misses |
|---|---:|---:|
|64KiB scan|90/768|90/768|
|64KiB mixed-hot|711/481|844/392|
|256KiB scan|1050/128|1050/128|
|256KiB mixed-hot|1240/128|1240/128|
|96MiB scan|1050/128|1050/128|
|96MiB mixed-hot|1240/128|1240/128|

Only constrained mixed-hot gives 18.5% fewer counted parsed-representation misses; default fixture fits regardless. At64KiB mixed CPU two rotations FIFO93.454/104.252ms vs94.097/88.270ms, small improvement median but host outliers in uniform scan and default. Actual native hit counts deterministic; timing noisy. No default new policy without genuine 96MiB pressure, byte-equal metadata accounting and contention tests. Existing roots exact lifecycle and cache proof unchanged. Separately, F40 graph-side tier summary already native current delta mark tier projection, F41 batch describe/negotiate and DF126 lost-commit reconciliation exist (durable exact reply after all restarts remains distinct), F42 DF133 MT19937 native checkpoints every512KiB, no duplicate implementation.
