# MA890: SST predictor failures start too late for a tiny fixed prefix
On pristine DF64, all four separately built native inputs retained stable recipe IDs, ordered groups and whole source digests. Instrumentation recorded the first unequal byte of each produced predictor stream; no encoding, selection order or check changed.

| Input | Fraction of attempts that failed | Aggregate equal prefix / produced bytes for failures | Failed before byte 64 | Failed before byte 256 |
|---|---:|---:|---:|---:|
| wide generated | 32.8% | 49.0% | 18.2% | 82.1% |
| source curl | 66.0% | 24.4% | 3.2% | 21.6% |
| source jq | 66.6% | 15.4% | 0% | 3.4% |
| source nginx | 66.4% | 19.0% | 0% | 3.9% |

A single 64-byte prefilter would hardly help the real-source inputs despite frequent failed attempts. There is more room for a coarse incremental mismatch check that stops between larger emissions while still comparing full output before success. The trace does not measure work before emission, byte-copy length or total CPU. [MA893](../MA893/PLAN.md) tests exact 512-byte checkpoints separately from owned scratch.
