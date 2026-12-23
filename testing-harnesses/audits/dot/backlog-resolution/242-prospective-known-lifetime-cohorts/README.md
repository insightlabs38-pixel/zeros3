# Prospective lifetime grouping across ordinary pack geometries

**Held strong policy model (F40/DF85/DF101/LR7)** against exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Distinct from018's current/history split guard.

The [2026 RocksDB partitioned direct-write BlobDB design](https://rocksdb.org/blog/2026/06/20/blob-direct-write-partitioned-blob-files.html) explicitly motivates lifecycle-aligned physical grouping while separating active staging from MANIFEST registration. Test a prospective known horizon from declared prefix classes 1,4,16 epochs, not hindsight about future GC. Actual native ingest interleaves authentic 128KiB ranges of five source/filesystem/ELF corpora, intentionally includes cross-class aliases. Native selected pack membership and exact actual stored record costs are measured after seal: 2285 distinct live data records, 132.2MB modeled data-only inventory across four native packs (excluding unrelated metadata and duplicate nonprimary copies). Predicted record death is the maximum expiry among every referenced root, not the first owner. Frozen layouts compare same-capacity arrival, strict per-class and shared-tail sorted classes, guarded against any increase in planned pack count. 4/16/64MiB target capacities.

Two native lifecycle panels: family-correlated known horizon with no unexpected retained roots, and randomly assigned horizon plus a snapshot of a subset of the short class created after the placement decision. Native DeleteObject/history prune at epochs1,4,16, snapshot release and final prune at20; exact current/history/snapshot reference census and deep Verify every epoch, final native reopen. Model counts data-only whole pack liveness (keep full if any record live), actual recorded payload/header/index prices, initial pack count and one-step live-byte carry if partially live. No physical re-encode/compaction or actual device-write result.

| Scenario / capacity | Arrival byte-epochs | Shared-tail byte-epochs | Initial packs (both) | Reduction |
|---|---:|---:|---:|---:|
| Known / 4MiB | 2.115B | 0.784B | 32 | 62.9% |
| Known / 16MiB | 2.115B | 0.810B | 8 | 61.7% |
| Known / 64MiB | 2.115B | 1.310B | 2 | 38.1% |
| Drift / 4MiB | 2.529B | 2.148B | 32 | 15.1% |
| Drift / 16MiB | 2.644B | 2.577B | 8 | 2.5% |
| Drift / 64MiB | 2.644B | 2.644B | 2 | 0% |

All shared-tail lanes met equal pack count. Strict known groups gained additional space-time reduction but added one pack in each capacity. Unexpected snapshot and uncorrelated lifetimes largely erase larger-pack gains; under drift4MiB shared-tail is even better than strict. This is a deliberately favorable known horizon scenario versus changed workload, not a universal predictive policy. Data lifetime from all roots is essential; do not infer it from a first-written key. A real implementation must compare existing carry/repack writes, metadata, index overhead, placement scheduling, TTL amendment and grace behavior in native maintenance, with actual root retirement and publication/reader leases. Gating only on equal initial count is insufficient as prior018 showed. No changed pack layout or GC default.

Reproduce exact owner plus test sources, Go1.27 GOMAXPROCS=2, ZEROS3_BACKLOG_242_ROOT matching fixture.sha256, run TestBacklogLifetime242KnownHorizon. Initial build unused import, initial snapshot prefix double separator in fixture corrected, initial receipts retained, final both actual native panels pass. No cumulative work.
