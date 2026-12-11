# MA1415: bounded builder index scratch helps only above small pack sizes

Test-only ordinary pack builder, DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. All 100 pack builds passed full readback proof with exact file SHA-256 and identical decoded index rows per shape. Output size and durability were unchanged. The benchmark times Finish only; 80-byte input records deliberately stress row density.

| Shape | Format | Finish allocation | Median Finish wall | Slab faster |
|---|---|---:|---:|---:|
| 16,384 rows | v1 | 1.90→0.80 MB | 1.51→0.85 ms | 5/7 |
| 16,384 rows | v2 | 1.38→0.54 MB | 1.89→0.80 ms | 7/7 |
| 98,304 rows | v1 | 6.42 MB→13.84 KB | 5.66→3.59 ms | 6/7 |
| 98,304 rows | v2 | 6.69 MB→13.84 KB | 5.75→4.04 ms | 6/7 |

Small packs rule out the unconditional slab. At nine rows, it grew allocation from about 0.58 KB to 13.7–13.8 KB and slowed format 1 in 6/7 pairs. The 257-row boundary saved nothing measurable. Retain the unmodified short path and test a conservative 4,096-row threshold independently, with boundary and actual larger-body controls. Do not extrapolate stress-row savings to regular byte count or disk size. These are TotalAlloc deltas, not live heap or RSS.
