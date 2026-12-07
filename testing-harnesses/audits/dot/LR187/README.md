# LR187: Drive packed accounting from the smaller exact set

**Promising for sparse resident inventories; no engine change here.** Final pack usage needs the intersection of verified live digests and current preferred physical copies. A live-driven census can avoid inspecting irrelevant resident records. A digest present as both a manifest and payload is counted once as a manifest. Loose-only digests, dict codecs, open segments, retired packs, and tier preference remain distinct. Do not skip a scan of on-disk locator levels: enumeration also validates rows.

Measured 144 mixed-role synthetic cells with 432 samples across scale, density and level count. Another 18 all-chunk cells control for role mix. All 72 exact oracle panels passed, including 1/2/4 levels, duplicate placement, loose-only keys, open/dictionary records and retired packs; race passed. At 524,288 entries and 1% live, single-level stock 22.74 ms vs sparse 0.69 ms; at 100% live sparse lost (206.02 vs 183.05 ms). The fused enumeration variant is not consistently superior.

The native paired fixture starts with 32,768 signed objects. Delete 32,512 objects and prune their history, leaving 256 verified objects, without repacking. All three variants produce identical complete per-pack reports on both closed-store copies. Median census only, 9 samples per arm, 12 calls per sample:

| Native fixture | Full enumeration | Fused enumeration | Live-driven |
|---|---:|---:|---:|
| All 32,768 live | 7.791 ms | 6.867 ms | 6.189 ms |
| 256 live after prune | 3.861 ms | 3.927 ms | 0.049 ms |

The post-prune native pack reports 16,707,517 reclaimable bytes; that is classifier output, not actual reclaimed bytes or whole-maintenance latency. Native confirm uses a single resident sealed index. Keep the dense and on-disk paths unchanged in the first engine candidate. Separate tests must apply maintenance and verify survivors before selecting it.

Reproduce on MA343 engine SHA-256 5cbf0d9792abcea7b37ac9f0982f2f48b6abf8fb9c62eece3302ee50ba8eacb3 with code/lr187_usage_test.go. Run the exact test and race, then the PackCensus and ChunkOnlyCensus benchmarks (GOMAXPROCS=2, GOGC=73, 55/70 ms, 3 repetitions). Copy the closed MA344 32768-object fixture. Set LR187_STORED_FIXTURE for TestLR187NativeCensus; on a second disposable copy apply LR187_PRUNE=1, then reopen with LR187_PRUNED=1. TestLR187NativeCounts checks the physical profile on both. Aggregate with code/aggregate.py. [Primary sources](SOURCES.md).
