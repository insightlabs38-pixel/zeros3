# MA1783: ext4 directory allocation omitted from small-pack pricing

Pinned DF79 engine. Native opt-in small-pack price test under a **64 MiB experimental target with a 16 MiB floor**, not the archive optimizer's 1 MiB target. 512 normal loose objects of 16 KiB incompressible data are either all live or 87.5% expired using native prune + GC. Stock economics and a forced minimum of 1 byte use the same native writer. Three rotated pairs; 16 ordinary signed exact range checks on survivors after reopen per arm.

| Case | Price gate | Forced compaction: allocated bytes reclaimed | New pack bytes written |
|---|---|---:|---:|
| All live | Deferred all 512 | 2,957,312 B | 8,423,504 B |
| After expiry | Deferred all 64 | 274,432 B | 1,053,008 B |

The gate's regular-file estimate omits directory blocks that compactBatch actually releases after packing. Most directories from expired records have no files left and are not touched by compaction; that is why the large pre-expiry benefit shrank by retention time. Forced compaction was substantially slower than the price-only decision (see receipt), and copied more bytes than it reclaimed. No forced packing policy recommended. MA1784 evaluates conservative credit at the real archive target.

No product change. Reproduce on pinned DF79 with `GOTMPDIR` on ext4: `go test -short -v -count=1 -run '^TestMA1783SmallPackDirectoryPricing$'` after adding the test to the root.
