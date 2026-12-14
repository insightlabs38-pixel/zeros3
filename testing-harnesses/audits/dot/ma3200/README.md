# MA3200 · Cache-presence probes hid real optimizer work

A full packed shadow initially returned the exact same cache hits
and graph as loose files, with zero reported encodes, but was much
slower. Two independent advisory paths decided whether to schedule
base indexes and matching programs using only loose file existence.
Route those predicates to the checked packed index while leaving the
authoritative frame reader and same full packed files unchanged.

| Scope | Base jobs: loose / packed old / packed routed | Routed allocation | Routed elapsed |
|---|---:|---:|---:|
| CMake | 0 / 16 / 0 | 0.940× | 1.170× |
| curl | 0 / 16 / 0 | 0.931× | 0.811× |
| libarchive | 0 / 16 / 0 | 0.940× | 0.935× |

Ratios are normal-lane medians vs loose. The unrouted packed lane
took 7.27–15.34× loose elapsed. Routing removed all 16 scheduled
jobs in every measured packed run, with 16–38 actual advisory hits
per scope. 54 normal and 54 race graphs retained exact output and
native hit totals. The archive prototype still is not uniformly
faster; no production format, writer or admission change.
The advisory signal is not proof of a cached result. MA3201 tests
the authoritative fallback when such a hint outlives the reader.
