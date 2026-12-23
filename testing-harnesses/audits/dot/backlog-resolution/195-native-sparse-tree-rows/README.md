# 195: selective native wide-sparse volume radix enumeration

**Accepted independent source patch** after negative broad iteration (186) and isolated treeNext experiment (190). Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, original engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, candidate/replay e3b36d9986c853e490d15bc171d9c8bd048b173c. Only treeRows changes: fanout >=256, queried node span >=64 slots, and <=1/8 present bits; otherwise original loop. Two-bitmaps leaf explicit zero/data order, exact original rank progression, no new map format, no change to treeNext, existing node validation or extent semantics.

Actual native 2048-block fixtures spanning contiguous, clustered and 128MiB-stride sparse geometry, mixed data and explicit zeros, plus holes. Fully folded native tree; reopen, 16 repeated exact extent comparisons per lane, all data/hole reads and deep verification. Initial two interleaved runs per engine, 12 lanes each (48 total). Wide sparse median 256 fanout 65.51→30.87ms; 1024 fanout 123.78→24.83ms. Identical allocation volumes. Narrow unchanged branch experienced one 173ms candidate host outlier; wide dense one 4ms outlier, hence independent confirmation rather than hiding them.

Fresh three interleaved confirmation pairs, exact native median wall milliseconds:

| Fanout | Stride | Stock | Candidate |
|---:|---:|---:|---:|
| 64 | 4096 | 0.658 | 0.638 |
| 64 | 128 MiB | 43.720 | 44.964 |
| 256 | 4096 | 0.479 | 0.404 |
| 256 | 128 MiB | 70.910 | 37.891 |
| 1024 | 4096 | 0.596 | 0.337 |
| 1024 | 128 MiB | 121.641 | 26.250 |

The important result is the stable 1.87x and 4.63x wide-sparse gain, not noisy submillisecond dense timings. Unchanged default64 path near parity. All randomized bitmap exactness, ordinary native cases, four concurrent Extents readers on a folded 1024-fanout tree under race, producer identity and byte-exact replay passed. Separate standalone qualification does not establish strict retire-all or full-suite coverage.

Reproduce by applying native.patch to exact owner engine, compiling with the included ordinary tests and running TestBacklogVolume186Tree (ZEROS3_LZRC131_ROOT must point to corpus directory containing ingest84/corpus/real-cldr-crd-concat), TestBacklogVolume186Bitmap, and -race TestBacklogVolume195ConcurrentExtents. Initial and repeated confirmation logs retained.
