# MA284: avoid the quadratic scan in wide ordered bundle trailers

**EFFECTIVE on wide verified bundles; narrow cases remain on the stock scan.** The current writer emits member offsets in order. On authenticated trailers with at least 128 records and 12 requested members, conservatively verify that offsets increase strictly, then binary search and compare the complete ID/offset/size tuple. Unordered trailers, equal offsets and small/sparse requests keep the stock scan. Select the first missing request in input order, as before. No order requirement added to the format.

| Signed whole verification, seven matched rounds | Candidate / stock | Stock A/A |
|---|---:|---:|
| 2 / 64 members | 1.086× / .999× | 1.106× / 1.009× |
| 128 / 256 members | .967× / .944× | 1.003× / .929× |
| 32 of 256 requested | .991× | 1.036× |
| 1,024 fully ordered | .939× | 1.024× |
| 1,024 unordered trailer | .971× | 1.085× |
| 2,048 fully ordered | .881× | 1.015× |

Discovery compared the native quadratic scan, a tuple hash map, and ordered search with a map fallback. At 256 dense ordered members, pure lookup ran at .16× with ordered search, but including JSON parsing changed that to .832×. The map option hurt narrower or sparse panels and was not carried into the selected patch. The confirmation table includes loopback transport, full-length and SHA proof, tail extraction, decoding, and checking every required tuple. For natural remote latency the same savings may be harder to observe.

6,000 deterministic regressions compare all methods with the stock first-missing ordinal; 24 native signed-response layouts compare complete error strings. Test input includes valid out-of-order layouts, repeated offsets, sparse expectations, and different extents. [Reproduce](REPRODUCE.md). This is not a new bundle encoding, persistent index, or change to acceptable old artifacts.
