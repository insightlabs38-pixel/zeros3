# MA486: optional layout removes 136 KiB per wide physical read

**Promising, not selected.** In both process orders, all 17 original fixtures replayed whole and by ranges exactly. Generic parse/marshal returned its exact original recipe. The two sources emitted identical SHA-256 recipe receipts for all 17, including exact narrow producers, DuckDB explicit layouts, the added Delta, BSS, Brotli controls and wide synthetic cases.

Fixed-work native physical 4 KiB read results (14 samples per width/source, 24 exact reads per sample, no measured collections):

| Columns | Baseline → omitted-layout allocated B/op | Allocations/op | Median process CPU |
|---|---:|---:|---:|
| 16 | 311,965 → 308,893 | 306 → 306 | 76.2 → 85.7 µs |
| 128 | 394,029 → 377,645 | 675 → 675 | 104.1 → 115.9 µs |
| 1,024 | 1,049,557 → 910,293 | 3,335 → 3,335 | 475.6 → 433.5 µs |

The 1,024-column allocation volume fell 13.3% (139,264 B) and CPU fell 8.8% in this test. Unlike the earlier slabs, this reduces bytes without changing call count. The small and middling controls show worse measured CPU; keep that evidence, and do not choose the candidate before testing the layout arguments and explicit-page CPU separately. Focused race/vet/build qualification is queued. No wire change, no metadata cache, no persistent retained state.
