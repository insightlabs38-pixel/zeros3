# Accepted independent compact native DEX mask descriptors
Exact DF215 standalone128aaad82a53ab7c4447e140bfa30dbe51bbdff8 SHA256 85318908823a9cbae7edd13331c096ec75996c0203f8c9ab0b07d44295399767. Explicit DEX private mask representation stores offset32, width3 and exact 2-bit symbols in uint64; existing full exact counted walk and generic CLR/arbitrary masks unchanged. Three independently pinned complete upstream Loop versions, stock-oracle native encoder versus candidate: exact metadata and every component, actual full decode original bytes. Existing generic physical ReadAt and short/fault observations exact; invalid mask symbol refused.

| Release | Median full encode allocation, stock | Candidate | Median CPU ratio (candidate/stock medians) |
| --- | ---: | ---: | ---: |
| 2.3.0 | 194748320 | 187088432 | 0.866 |
| 2.3.1 | 194800960 | 187133296 | 1.011 |
| 2.3.2 | 194807992 | 187140232 | 0.853 |

About7.66MB less transient allocation per actual full encode (~3.93%); exact malloc counts essentially unchanged. Host timing varied, so no broad CPU speed claim; measured normal full-encode medians no material control regression. Normal, race, updated producer identity and exact no-fuzz replay all0. Original native representation bytes unchanged and no extra walk, no generic source behavior change. Accepted independent native patch, not cumulative.
