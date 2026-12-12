# LR708: signed readback from real offloaded cold packs
Real cold repacks of two release TAR cohorts: nginx and curl, each as 24 separate objects. Stock native cold vs test-only independent cold encoding; signed S3 GETs/ranges through ZeroS3, against locally offloaded packs with the real read index and a bandwidth-shaped loopback S3 service. Cold native packs held six dictionary records per family (two copies); 64 nginx records and 76 curl records used native, versus 64/77 ordinary DEFLATE baseline. All 4,608 signed responses matched exact bytes and expected status across 96 waves. Cold wave starts with empty serving/remote caches, not every request independently cold; warm wave repeats the same trace. Disk cache disabled to isolate the portable memory/network path.

| Cold trace | nginx fetched bytes native / independent | curl native / independent |
|---|---:|---:|
| Arbitrary 4 KiB | .88 | .84 |
| 4 KiB across nominal 64 KiB object positions | .85 | .89 |
| Whole objects | .86 | .87 |

The byte ratios held across both bandwidths and 1/8 clients. The large modeled span-only difference from LR706 narrowed to 11–16% range fetch savings after real packing, page rounding, readahead and cache sharing. The native range path made more backend requests (1.12–1.67x), while whole GET counts were near parity. Native usually consumed substantially more process CPU; range and whole p95 varied by queue, bandwidth and workload, and two single waves had pronounced outliers. Each condition here is one 48-request wave, not a generalized p95 or a production network result. "Cross" refers to logical object positions, not a proof that each request crosses an actual CDC record boundary.

LR709 rotates codec order and repeats sensitive cells. No default change. To reproduce from the audit harness root, run bash lr708/run.sh. The earlier compilation-only attempt used optional test helpers; this runner carries the equivalent cache cleanup itself.
