# MA4746 complete: read-ahead and page rounding in remote rewrite

The MA4742 stock repack/re-offload lifecycle, expanded to 18 cells:
1/8/24 live records, contiguous versus spread, normal cache versus
cache without read-ahead versus direct ranges. Cache mode is changed
only around serial repack and restored before signed GETs. Ordinary
and race matched actual source response byte counts and requests,
local writes, remote replacement/proof bytes, grace and collection.

| Retained shape | Cached bytes/GETs | No read-ahead bytes/GETs | Direct bytes/GETs |
|---|---:|---:|---:|
| 1 head | 16,384 / 1 | 16,384 / 1 | 6,160 / 1 |
| 1 tail | 18,640 / 1 | 18,640 / 1 | 6,160 / 1 |
| 8 contiguous | 114,688 / 4 | 65,536 / 4 | 49,280 / 8 |
| 8 spread | 182,480 / 8 | 182,480 / 8 | 49,280 / 8 |
| 24 contiguous | 198,864 / 5 | 163,840 / 10 | 147,840 / 24 |
| 24 spread | 198,864 / 5 | 198,864 / 13 | 147,840 / 24 |

For eight spread, page rounding (not speculation) accounts for most
extra traffic. For 24, default caching saved 19 requests despite
reading the full old object. For eight contiguous, disabling
read-ahead cut 49,152 bytes with the same request count. The fixture
has no foreground cache competition; do not change the global cache
mode. Price bytes and requests separately, with geometry and verified
replacement size, before changing DF118. Single-run elapsed fields
are diagnostic only. [MA4748](../ma4748/PLAN.md) tests bounded grouped
ranges as another control, outside the writer.
