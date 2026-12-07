# MA308: Consume one restart-directory snapshot per eviction burst

**Selected on the audit overlay.** The fallback for unregistered cache files
traverses a sorted directory read instead of relisting it after every
unlink. It refreshes the snapshot when exhausted under continuing pressure.
Known ranks, cache order, physical charges, protected keys/handles, and CRC
verification are unchanged. This is the cost of the existing policy, not a
change to which registered versus inherited group goes first.

| Files / evicted | Candidate / stock median paired | A/A | Allocated bytes stock → candidate |
|---|---:|---:|---:|
| 256 / 1 | .958 | 1.309 | 30.6 → 30.6 KB |
| 1,024 / 11 | .113 | 1.159 | 1.32 MB → 148 KB |
| 1,024 / 190 | .0261 | .949 | 21.0 MB → 251 KB |
| 4,096 / 360 | .00608 | 1.032 | 199.6 MB → 776 KB |
| 4,096 / 1,600 | .00567 | 1.009 | 714.8 MB → 1.50 MB |

Five rotations with two stock arms, real ext4 files. The final case spent
about 2.55 s → 13.9 ms during the locked eviction operation. These are
cumulative allocation bytes, not peak or resident RSS. This is a forced
burst, not a production request latency or frequency estimate.

75 paired cases verify identical survivor names, physical byte accounting,
keepers (registered and unregistered), and in-flight entries. A nonempty
untracked directory is left intact on unlink failure, and a later burst
retries normally. Existing native cache restart/corruption/torn/eviction
and physical open-handle lifecycle tests provide additional coverage.
