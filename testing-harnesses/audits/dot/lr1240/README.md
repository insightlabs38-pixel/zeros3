# LR1240: completing a remote bundle is not enough to select it

Primary sources:
- [MINOS, FAST ’27 prepublication, §§2–4](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf): observed invalidation cohorts can reduce later copying; the perfect-knowledge separation oracle is not an online policy.
- [DisCoGC, FAST ’26, §§3–5](https://www.usenix.org/system/files/fast26-bian.pdf): it can discard contiguous dead ranges in place. ZeroS3's immutable provider keys do not have that primitive, so a partial rewrite cannot be counted as old bytes released.
- [PASCAL, PVLDB 2026, §§3–4](https://www.vldb.org/pvldb/vol19/p4209-zhang.pdf): concurrent maintenance tasks share a changing budget. Model variable carry capacity rather than transferring the reported latency effects.

`node lr1240/model.mjs` sweeps 2,430 deterministic three-cohort scenarios.
The metric is old-object bytes still held after each epoch, integrated over
epochs. Inputs vary member counts, relative sizes, arrivals, backup
release time and per-epoch pack capacity. The exact small oracle enumerates
all integer member allocations that use available work; it is allowed future
knowledge. Each member is consumed once, never over cap. No partial release.
This is a count-cap model, not a replay of ZeroS3's ranker, provider byte
cap, GET traffic, local staging floor or foreground latency. Model assumes
eligible work independent of moving other members and only counts originals.

| Shadow policy vs interleaving control | Wins | Ties | Regressions | Misses oracle |
|---|---:|---:|---:|---:|
| Best bytes per remaining member, fits now | 1,348 | 968 | 114 | 1,293 |
| Same, only if not held by backup now | 1,535 | 872 | 23 | 1,061 |

Equal disjoint 4-member cohorts finish one original a full epoch earlier
(200→100 old-byte-epochs). Cap one still advances in every epoch even
when no group initially fits. A backup-aware choice beats completing an
immediately unreleasable cohort (4,700→4,500). But even the backup-aware
policy can lose: it defers early partial progress on a 900-unit original
whose pin releases at epoch 3, causing 3,180→3,720 over six epochs.
No production scheduler change. MA5018 should measure real interleaving
and early progress rather than assuming either a win or an actual deletion
from the model. Never make ranking or predictions an authorization check.
