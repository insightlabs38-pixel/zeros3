# MA1997: warm remote read-index replay with verified parser data

Indexes came from ordinary offloaded ZeroS3 packs. The experiment
copied those genuine stub/index bytes under distinct path keys,
loaded and SHA-verified every index through the normal parser,
then measured 32,768 cache hits per arm in four rotated pairs.
Each lookup preserved the identical parsed index pointer for its
path and sidecar digest.

| Real parsed cache entries under aliased paths | Charged bytes | Median CPU, stock → linked |
| --- | ---: | ---: |
| 32 | 94,016 | 6.51 → 1.13 ms |
| 512 | 1,483,456 | 63.71 → 1.55 ms |
| 4,096 | 11,858,128 | 477.21 → 2.69 ms |

No timed allocations in either arm. Initial parsing and backend
body I/O are excluded. The result confirms the recency bookkeeping
bottleneck even below the 32 MiB budget; it is not a whole GET
speedup or an assertion that typical deployments keep 4,096
different indexes warm. The aliases use genuine parser data
but deliberately sample a larger path fleet than the fixture
uploaded to the endpoint.
