# LR152: Pin physical locations, not just content hashes

**PROMISING invariant; retain offline leases.** MA236 showed that
a reintroduced digest need not pin its old address. The converse
matters too: an old reader can still own the original address after
a valid new locator is published. Four [full sources](SOURCES.md)
motivate proving the two sets independently.

Two–three physical slots per digest, two digests, up to two pinned
readers and single/joint roots. BFS covers depth 10 and a separate
depth-14 expansion, with actual write/relocate/open/expire states
and authority, not wall-clock expiry. Counts are finite model results
and compare different reachable state sets, not production odds.

| Depth 14, three slots | Transitions | Lost-reader transitions | Excess pinned slots over visited states |
|---|---:|---:|---:|
| Exclusive offline | 365,787 | 0 | 90,006 |
| Exact physical pins | 444,612 | 0 | 0 |
| Protect every copy of a live digest | 368,118 | 0 | 85,710 |
| Keep current roots only | 420,486 | 48,012 | 0 |
| Retarget an old reader to current address | 420,303 | 44,652 | 10,494 |

The ext4 check makes the implementation constraint concrete.
Unlink leaves the original open inode's full 8 KiB readable and
allocated. Reopening its recycled pathname reads the new inode.
Punching 4 KiB in place changes the bytes seen even through a
held descriptor. A file descriptor alone cannot authorize online
block punching, and its read survival is not immediate reclamation.

No code to relax Store leases is selected. Actual reader lifecycle,
persisted authority and the old executable feature fence are all
required. Focus on improving work *while* holding the proven lease
before attempting generation-pinned online collection.
