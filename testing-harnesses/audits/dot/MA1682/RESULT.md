# MA1682 | Complete signed LIST portfolio across raw and compressed packs

DF77/78, 420 exact output objects per lane with long compressible annotations and variable chunk rosters; legacy retains a separate oversized manifest fallback. Compare stock, the MA1680-like portfolio (plain reservation, stored scratch and compact decode isolation), and that portfolio plus bounded distinct decoded scratch. Sealed packed manifests are confirmed raw in the first two lanes and compressed in the last two. All 1,008 complete signed XML responses matched their lane's stock baseline.

| Route | Allocated B/request, stock / intermediate / complete | Median CPU ms, stock → complete |
|---|---:|---:|
| Compact, raw | 1,379,908 / 313,293 / 313,270 | 2.17 → 1.34 |
| Legacy, raw | 2,824,629 / 1,550,873 / 1,550,855 | 6.71 → 5.87 |
| Compact, 420 compressed manifests | 1,467,468 / 1,280,516 / 318,315 | 2.77 → 1.95 |
| Legacy, 419 compressed manifests | 2,904,437 / 2,843,075 / 1,583,455 | 7.50 → 6.64 |

Decoded scratch adds the expected allocation gain on compressed routes without charging raw routes a meaningful per-request cost. The complete experiment cut about 77–78% of allocated bytes in compact lanes, and about 45% in legacy. These are controlled annotation-heavy store results, not normal endpoint averages. [MA1681](../MA1681/RESULT.md) qualifies the clean patch, cap, non-aliasing and both Linux builds.
