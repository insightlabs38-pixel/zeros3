# LR21: does overlap-aware ownership recover bytes after pruning?

**Frozen verdict: NEGATIVE_WITH_EVIDENCE.** Against tested DF37 `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`, overlap ranking changed neither the 24 authentic older ZeroS3 revisions nor the 24 pinned Redis revisions, each with three native rollovers. The last Redis survivor after actual GC retained 463,870 representation-reachable bytes + 114 B of root metadata in both arms; allocated store bytes were 6,193,152 B in both. This fails the predefined 5% authentic storage gate. The direct SHA-256 control had zero owning sections and zero rollovers. [Methods and primary sources](SOURCES.md) · [Freeze and gates](HOLDOUT.md).

| Development control | Actual result |
|---|---|
| Overlap on seeded rotation | Representation-reachable bytes 434,392→252,206 after keeping only the last object, stale targets 191,102→47,386 B, and whole-store allocated bytes 5,992,448→5,943,296. A strong conditional effect, not evidence of a universal rule. |
| Overlap on authentic older ZeroS3 | Zero change in closure or allocation at all retention points. Last-one representation used 1,121,232 B, including 148,004 B of graph-unnecessary target bytes. |
| Force one full current section only at the standard rollover | On the authentic development history, fewer stale target bytes in the final closure but larger retained index bytes. Last-one closure grew from 1,121,232 to 1,254,733 B. The rollovers also moved, so one-time ideal compaction and an ingest policy are not interchangeable. |
| Two-weight stale-row price | Same benefit as overlap on rotation, but its approximate score raised the projected steady final closure from 328,957 to 471,913 B; not selected. |
| Redis authentic holdout | 149,423 B of stale node data remain reachable through index-level ownership even though not needed by the last graph. Stock and overlap retained the same index files/digests at their actual cap crossings. |

Five matched Redis build pairs had paired median −5.5% (3/5 faster; unpaired medians 193 and 203 ms). This meets the no-large-overhead gate but is not a speed claim. Reported logical component bytes, physically reachable chunk bytes, full-store file bytes, and allocated blocks are distinct; the full store still includes original CDC data. Pinned non-contiguous roots are an exact union diagnostic, not a separate disk prune experiment.

The four tested policy code paths and ordered GC evidence are archived. No default policy recommendation follows from the failed authentic gate.

## Separate, post-holdout experiment: resection after real retention

After the frozen ingest test, I tried a **different operation** in disposable single-owner stores: enumerate the last verified graph, write an exact current-node owning section and recipe, prove the original object, atomically replace its representation root, then rerun native GC and restart. It did not rewrite live node bodies. This is executable test code, not a qualified online maintenance feature.

| After keeping only newest | Representation-reachable bytes before → after | Allocated store bytes before → after | New section + recipe wire bytes |
|---|---:|---:|---:|
| ZeroS3 development | 1,121,232 → 923,421 (−17.6%) | 15,945,728 → 15,560,704 (−385,024 B) | 205,941 |
| Redis held-out history, **exploratory only** | 463,870 → 279,937 (−39.7%) | 6,193,152 → 6,258,688 (+65,536 B) | 63,925 |

Both eliminated every graph-unnecessary target from the representation closure and preserved the exact bytes after reopen. Redis GC did not immediately reclaim bytes from physical chunks in that layout, while the fresh metadata consumed allocation. Treat this as evidence for coupling surplus ownership cleanup to measured pack reclamation, not as another held-out win for overlap ranking. Next compare a preauthorized offline maintenance stage with and without resection against matched files and normal repack economics.

**Qualification:** actual prune/GC and exact replay for all held-out retention points; signed forced-native transcript matched after pruning, and the pruned key was not served. Targeted Merkle revision/virtual-section suites, focused race detector, and the uninstrumented standalone overlap build passed. The exploratory resection used exact proof, real root publication, native GC and restart, with no claim of concurrent safety, crash testing, or physical savings across stores.
