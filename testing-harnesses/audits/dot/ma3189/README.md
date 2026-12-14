# MA3189 · Repeated snapshot sessions after compact index changes

Every arm used the MA3186 guard and compact UUIDs unchanged. Three
authentic release namespaces provided real CMake, curl and libarchive
paths with a bounded 96-manifest pool per store. Each arm ran in a fresh
process, two balanced pairs by archive, four simultaneous live tokens
and 448 exact signed replies per process (5,376 total). Three opens
reproved the first index and charged exactly the same per-token bytes.

| Namespace | Live heap, median ratio | Open allocation | Open wall | Open CPU |
|---|---:|---:|---:|---:|
| CMake, 29,126 rows | 0.252× | 0.291× | 0.389× | 0.391× |
| curl, 4,574 rows | 0.256× | 0.291× | 0.581× | 0.557× |
| libarchive, 1,683 rows | 0.254× | 0.345× | 0.758× | 0.813× |

The stock curl timing had a large opening outlier. Allocation and live
heap improved in all six pairs; signed point timing did not improve
consistently, including curl. No physical disk or first-open speed
claim. Heap observations include only held live Go objects and are
not RSS. Allocation includes forced-GC measurement overhead.

Legacy concurrent reproof, distinct IDs with the same rows, three
independent signed replies, fifth-token refusal, missing-page refusal
and expiration/close were checked under native and race tests. This
remains an experiment. MA3192 qualifies a separate, paged-only bounded
variant; it will not treat metadata stat fields as an integrity proof.
