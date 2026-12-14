# MA3156 — release holdout for direct whole-source writes

Current owner. Actual authoritative curl and libarchive release delta
bodies plus a plain unmodified control; five interleaved
baseline/candidate/identical-baseline triples. All 135 output digests
match. For each ~26 MB delta, copied bytes fell from about 26 MB to
256 KiB per materialization. The unmodified plain route does not change.

| Family | Paired CPU vs stock | Identical stock vs stock | Allocated bytes |
| --- | ---: | ---: | ---: |
| curl | 0.982× | 0.996× | 1.000× |
| libarchive | 0.973× | 0.913× | 1.000× |
| plain | 1.214× | 1.074× | 1.000× |

Three of five CPU pairs favor the candidate on each delta, but libarchive's
same-path control gains more and wall results include outliers. The
plain route has identical bytes and allocations; no cause attribution
from noisy short comparisons. Hold adoption. CPU does not follow the
copy counter, and the 26 MB curl reads still allocate about 95 MB each.
MA3163 profiles that remaining allocation separately, without a throughput
claim or a new format.
