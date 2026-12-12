# MA2067: exact-size buffers for serving primed frame dictionaries
Standalone patch against `4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine
`4304b3feb59df7c466eea6bd258788ac84c17abc`. Aligned with MA2065's observed
real descriptors: reserve the bounded sum of all parsed segment sizes once,
then read the same authenticated base ranges into capacity-limited subslices.
Successful dictionary bytes and counters are identical; an incomplete source
still refuses the dictionary and is not counted. No format, authentication,
or candidate-choice change. Regenerating the source stamp changed no
reviewed producer closure digest; O/P plan-cache keys stay put.

With dictionary descriptors emitted from official release members and an
in-memory ReaderAt over their bases, measured assembly-only results:

| Broad-dictionary family | Median wall ratio | Allocation ratio |
|---|---:|---:|
| curl | 0.636 | 0.801 |
| nginx | 0.784 | 0.667 |
| zstd | 0.506 | 0.609 |

Ratios are seven alternating samples, model assembly only, not general
signed service throughput. The one-window lane kept the same byte
allocation and mixed time. No additional range backend reads are claimed.

Qualification: 144 exact encoder comparisons, 54 exact signed lifecycle
responses, assembly payload/counter controls and short-source refusal.
Five focused tests, three race tests, both Linux builds and fresh portable
patch staging passed.
