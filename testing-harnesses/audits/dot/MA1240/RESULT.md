# MA1240: sparse projection wins, dense file-backed projection does not

**Outcome: preserve MA1242's full binary walk as the conservative port.** The synthetic projection fixture used 40,000 distinct verified record bodies, 40 physical packs, 9% older duplicate copies per subsequent pack, and eight additional absent keys per roster. The same inventory served resident and five-run persisted locators. Every roster's pack-exclusion set matched the incumbent full binary walk. Five interleaved triples per lane, each looping the same work eight times. Exact inventory hash is in the raw receipt.

| Locator / manifest keys (including misses) | Full walk CPU | Direct CPU | Batched CPU | Full / direct / batched alloc |
|---|---:|---:|---:|---:|
| Resident / 321 | 21.0 ms | 0.23 ms | 0.17 ms | 80 / 28 / 28 KB |
| Resident / 40,008 | 25.1 ms | 24.4 ms | 21.2 ms | 80 / 28 / 28 KB |
| Five runs / 321 | 91.2 ms | 1.05 ms | 0.60 ms | 10.60 / 0.35 / 0.35 MB |
| Five runs / 5,008 | 83.2 ms | 10.4 ms | 10.0 ms | 10.60 / 5.19 / 5.19 MB |
| Five runs / 20,008 | 86.8 ms | 47.7 ms | 47.7 ms | 10.60 / 20.69 / 20.69 MB |
| Five runs / 40,008 | 81.6 ms | 81.5 ms | 82.4 ms | 10.60 / 41.36 / 41.36 MB |

Medians are of eight-operation samples. Full persisted iteration uses different counters from point reads; zero tracked point rows does not mean zero source I/O. Batched lookup did not reduce point row counts or allocation on the persisted lanes. This bounds a possible density-based guard, but it does not establish the manifest density or end-to-end effect of a real offload. Measure a large real sparse plan and a dense/retirement control before adding any threshold, with MA1239's projected maps as an independent differential oracle.
