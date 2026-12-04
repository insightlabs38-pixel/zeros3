# MA17: offline repack and online maintenance

DF32 tested source, lines 32118–34160. **Eight independent selected changes:** one defensive grace-gate fix and seven planning or scratch changes. The two superseded alternatives are also retained. No store format, protocol, default, or production source file on the publication branch changed.

## Grace gate first
A source review found that the gate's retained state did not cover unfinished prior grace work. That falls short of the documented guarantee used by writer reconciliation and reader retirement. The candidate keeps a bounded pending receipt and uses one deadline across the prior and current grace work, without adding locks to request entry or exit. Patch-level contract checks and the existing healthy maintenance suites qualify the defensive behavior; no observed production incident or end-to-end failure is asserted.

## Seven performance paths
| Path | Result and limits |
| --- | --- |
| Stable bounded repack prefix | Choosing eight out of 4,096 candidates: 2.28 ms to 15.9 µs, with one new 1,280-byte allocation. Preserves source order for equal reclaimable bytes. |
| Exact recon pack membership | 4,096 candidates: 2.01 ms to 61.4 µs; 1,536 bytes for a bounded bitmap. Sparse ordinals use an exact map; tiny lists keep the scan. |
| Dense recon layout keys | 4,096 pieces: 2.60 to 1.02 ms and 1.47 to 0.72 MB/op; same ranks in both layout modes. |
| Immutable locator coordinates | 4,096 pieces: 3.26 to 1.43 ms; 1,054 to 43 allocations. Same window counts, positions and pack-cut model. |
| Probe cluster median scratch | 4,096 pieces: 91.6 KB to 960 B/op; exact cross-cluster counts. |
| One-pass sealed pack mark | 4,096 pack entries: paired −8.0% wall with effectively unchanged allocation. Small timing inconclusive; exact FNV identity and membership. |
| Bounded probe scratch | Native B5 authority family, three records, 64 probes: 10.49 to 10.22 MB/op and 127 fewer allocations. Wall inconclusive, identical probe trace. |

Timing is median in the locally measured lanes; synthetic large metadata lanes are not service throughput or common pack inventories. [Reproduction and affected suites](REPRODUCE.md), [method and equivalence](METHOD.md), [raw receipts](raw/).

The copy-heavy row-sort and map-only membership arms are useful attribution, not integration choices. The larger algorithmic options for maintenance source work belong in MA18 with actual copy/retire effects and F19's separate planner work left independent.
