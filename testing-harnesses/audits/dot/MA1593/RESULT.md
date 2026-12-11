# MA1593: cache the last verified dictionary within a packed read run

DF73/74. Same immutable pack within a run. A successful lookup of
one exact digest may satisfy the next lookup of that digest in that
run. Failures are never cached and record validation is unchanged.
Actual cold LZRC curl/nginx packs, 100 exact signed streams. Lookup
counts are in an untimed whole-object pass; CPU and allocation are
measured with lookup instrumentation disabled.

| Run size | Named dictionary resolutions per curl read | Median CPU ratio | Median allocation-count ratio |
|---|---:|---:|---:|
| Stock 1 MiB cap | 109 -> 2 | .965 | .937 |
| Short 64 KiB cap | 109 -> 40 | 1.014 | .969 |

The single-client speed win is not consistent despite removing
repeated global dictionary cache work. MA1487 independently
eliminates a small allocation on each cache hit; this test does
not establish a separate allocation gain when that fix is applied.
Check their interaction before recommending integration.
