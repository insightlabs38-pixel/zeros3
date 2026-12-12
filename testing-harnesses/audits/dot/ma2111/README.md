# MA2111: CPU envelope of segmented cache histories

Same binary, nine interleaved pairs per deterministic native-cache
trace. Both modes use exactly the same keys, admission, wrap, reuse,
scan boundaries and purge events; every native final counter matches.
This controls bookkeeping overhead without network or frame decode
cost. Traces intentionally span different sizes and purging intensity;
they are not measured service traffic.

| Case | CPU median ratio | Wall median ratio | Candidate CPU wins |
|---|---:|---:|---:|
| Mostly hit | 1.011 | 1.007 | 3/9 |
| Saturated loop | 1.002 | 1.006 | 4/9 |
| Short-lived, small working set | .869 | .840 | 7/9 |
| Saturated, frequent purge | 1.039 | 1.051 | 3/9 |

Typical hot and saturated loop controls are near parity; the severe
purge control can cost a few tens of nanoseconds per cache request.
Do not claim uniform speed. First-use idle/sparse heap savings still
motivate the patch. The severe control repeatedly purges in the same
stream, so test real service frequency before tuning this path further.
