# LR87: bounded pack descriptor caches

**NEGATIVE_WITH_EVIDENCE for a default change.** Four cached descriptors can help intentionally interleaved packs; practical fixture gains were too small to justify replacing the existing one-descriptor worker. Retain the laboratory patch and diagnostic.

| Workflow (384 native proof calls unless noted) | 1 slot | 2-slot LRU | 4-slot LRU |
|---|---:|---:|---:|
| One pack | 2 | 2 | 2 |
| Grouped four packs | 6–8 | 8 | 7–8 |
| Alternating two packs | 384 | 4 | 4 |
| Alternating four packs | 384 | 384 | 8 |
| Phased hot sets | 221 | 70 | 29 |
| Interrupted scan | 276 | 36 | 14–16 |
| Random over eight packs | 346 | 289–290 | 200–201 |

Numbers are instrumented attempted opens at 4 KiB, two workers, native 32-record blocks and one 384-record window. The full 420 native samples span two widths and three worker/window shapes. Ordered digests, exact verification and bounds passed every cell. The 1,440-cell independent model recovers the sharp capacity cliff and confirms that window size and worker assignment can radically change it. Its tiny admission heuristic improved interrupted-scan opens modestly (144→134/124) and stays model-only. It is not a paper implementation.

In 24 actual maintenance executions across two race-tested passes, multisource repack was unchanged (79 total opens); large parallel repack used roughly 2,031–2,052 opens in every mode; mixed-tier rebalance went 521→513→507; remote staging was unchanged to a few opens despite staging real loopback pack stubs. Runtime under the race detector is not a speed claim. These fixtures do not establish a production locality distribution.

Slot capacity bounds apply per worker, not process-wide; at most two or four pack descriptors are held by that worker, with eviction before opening. Explicit tests check that reloading the snapshot closes all old file handles, read I/O failure clears slots, reopening works, and final worker close closes the OS descriptor. Both normal and targeted race receipt passed. No data format, ordering, storage footprint or chosen engine-source changes.

**Next test if warranted:** collect short owner/pack-ID traces from real packs only where baseline handle miss rate is large; sample CPU and FD peaks separately. Require an end-to-end gain beyond noise and a budget under concurrent foreground activity before enabling more handles. See SOURCES.md for new primary literature and REPRODUCE.md for commands.
