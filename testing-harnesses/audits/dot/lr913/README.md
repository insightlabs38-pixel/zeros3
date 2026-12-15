# LR913: price discardable work before changing pruning policy

- [Robust Predicate Transfer with Dynamic Execution, VLDB
  2026, §5](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/rpt%2B-vldb26.pdf)
  abandons optional filter construction when observed benefit
  declines or projected work exceeds a budget. ZeroS3 can
  abandon an optional proof, never the incumbent validation.
- [Selective Late Materialization, VLDB 2025, §5.6–5.7](https://www.vldb.org/pvldb/vol18/p4616-liu.pdf)
  finds that decoding and clustered-vs-dispersed hits can
  reverse a materialization decision. Price controlled
  clustered/interleaved expiration separately here.
- [Jasper, VLDB 2026](https://www.vldb.org/pvldb/vol19/p1142-ding.pdf)
  derives cost from coverage and actual accessed data.
  The transferable part is reevaluating after distribution
  shifts, not changing ZeroS3's physical layout.

The hosted model distinguishes parsed entries from allocated
entries. In the all-late case, eager proof checks 960 entries
twice; the cooldown reduces duplicate visits to 70. In the
mostly-old→young change it gives up 11 of 48 possible
certificates during recovery. Interleaved old rows do not
trigger the consecutive-miss guard. These counts predict no
latency on their own. MA3369 tested the observed work in
native plans; MA3370 tests charging early misses as well.

The weighted extension in the same simulator reduces
all-early duplicate checks from 192 to 22. It still cannot
avoid 480 duplicate visits in the alternating late case
without abandoning successful adjacent young proofs. MA3370
prices these difficult arrangements natively before adopting
an adaptive rule.
