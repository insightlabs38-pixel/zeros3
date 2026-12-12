# MA2279: Apply leaf-path deferral to a separate read-only tier census
DF82/DF83, real 4,096 loose physical chunks. The existing census needs a
name, digest, and file Info, not a joined leaf path. Compare the original
WalkDir with the same lexical recursion without a path string per leaf.
A selected-reference control contains 271 existing digests, not a change
to liveness or routing. No tier move, removal or logical scope change.

| Referrals counted | Candidate CPU vs stock A / B | Candidate allocated bytes vs A / B |
|--|--:|--:|
| All live (4,096) | 0.919× / 0.987× | 0.892× / 0.892× |
| Selected live (271) | 0.924× / 0.837× | 0.800× / 0.801× |

Nine rotated triplets, all 54 native census maps equal in every digest and
size. Allocation savings held in all 18 candidate/control pairs in each
lane. Identical-stock CPU B/A was 1.054× and 1.095×, so don't promote a
precise speed claim or infer whole rebalance throughput. Share the simple
walker with MA2278 only if a clean combined qualification holds.
