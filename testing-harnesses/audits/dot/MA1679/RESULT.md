# MA1679 | Separate decoded scratch for the compressed manifest path

Pinned DF77/78. Use real stock recompressed packs with deliberately compressible annotations and varied manifest rosters. All packed manifest routes were actually compressed (420/420 compact and 419/419 legacy plus one separate large legacy manifest). Both arms already reuse the stored-record buffer. The second arm also lends the verified decoder a separate request-local output slice, so compressed input and decoded output never alias. Hash, codec termination, header, refetch, and loose fallback behavior remain unchanged.

| Format | Allocated B per signed 420-result response | Median warm CPU | Median warm wall |
|---|---:|---:|---:|
| Compact, compressed packs | 1,394,341 → 427,698 | 3.32 → 2.15 ms | 2.58 → 1.94 ms |
| Legacy, compressed packs | 2,864,211 → 1,603,070 | 8.14 → 7.31 ms | 6.92 → 6.46 ms |

All 504 signed XML responses matched exact stock-by-arm bytes. On these compressed-heavy controls, allocation drops about 69% and 44% vs. *already reusing the stored buffer*. These are controlled annotation-heavy figures, not a general forecast for all compressed LIST. The combined arm and concurrent native qualification are separate follow-ups. No persisted format/default cache change.
