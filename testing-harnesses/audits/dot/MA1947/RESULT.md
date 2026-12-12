# MA1947: Build B7 postings in their final arrays

Scatter directly to split hash/owner arrays instead of constructing
a complete intermediate array of padded records. For short
buckets, stable insertion sorting preserves owners' ascending
order at equal hashes; wide buckets sort the pair in place.
Separately, advancing the directory starts as cursors lets each
resulting end be shifted back into its verified final position.

| Native feature input | Stock / combined allocated MB | Stock / combined CPU ms |
|---|---:|---:|
| Compiler SSA, distributed | 7.16 / 3.21 | 7.75 / 5.62 |
| net/http, distributed | 13.59 / 6.70 | 12.01 / 10.60 |
| Compiler SSA, dense prefix control | 7.16 / 3.11 | 46.23 / 40.03 |
| net/http, dense prefix control | 13.59 / 5.91 | 81.67 / 73.38 |

Six rotated repeats, 236,528 and 447,176 postings. Both
interventions screened separately. Every hash, owner, directory
position and tested ranked result matches. No saved retained
payload, no claim about whole optimizer/network throughput.
