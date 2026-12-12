# MA2001: warm signed GETs with small and large index caches

Four rotated pairs of 312 exact signed 4 KiB GETs on one
ordinary ZeroS3 loopback server. Customer-facing requests used
the existing raw read index path. Seeded 32 or 4,096 real parsed
index aliases, warmed backend pages, and cleared the fully
decoded chunk cache so the index was exercised. Each lane had
652 index calls, zero backend GETs and exact response bytes.

| Warm aliases | Process CPU, stock → linked | Wall, stock → linked |
| --- | ---: | ---: |
| 32 | 57.28 → 61.35 ms | 47.64 → 53.60 ms |
| 4,096 | 66.88 → 54.73 ms | 56.15 → 44.60 ms |

All four small-cache pairs got slower in this sample; all four
wide pairs got faster. One stock wide run was a large outlier,
left in the receipt. This cannot justify a universal full-GET
speedup. Validate the small-cache penalty against same-binary
stock/stock and a larger paired throughput replay before using
the change as a deployment recommendation.

Reproduce using the pinned DF79 package, first running the
MA1997 generator to add its experimental linked cache and then
this generator to select it for the probe. Add this test and run
go test -short -v -run '^TestMA2001SignedWarmIndexLookupImpact$' -count=1 .
