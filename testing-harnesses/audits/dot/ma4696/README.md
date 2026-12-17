# MA4696 complete: signed holdout rejects a fresh-fork speedup

On exact DF121/122, five rotated stock/lazy/stock rounds each forked
128 mixed source objects (eight 3 MiB, 120 4 KiB) and reran the same
prefix IfUnchanged. Each phase used one real signed namespace batch,
no per-entry fallback, and equal outcomes. Ninety signed GET bodies per
lane matched exactly after publication and rerun.

Median ordinary results, A / lazy / A2:
- Fresh wall: 41.17 / 44.35 / 41.64 ms; fresh CPU: 79.14 / 85.48 /
  80.88 ms. Lazy was slower than both controls in four of five rounds
  for wall and also four of five for CPU.
- Unchanged wall: 3.16 / 2.66 / 2.33 ms; allocation: 1.007 / 0.954 /
  0.992 MB. The bounded allocation saving is more consistent than
  timing. Race fresh time was within the controls; race unchanged
  improved in four of five wall rounds.

[MA4694](../ma4694/README.md) remains a qualified standalone patch, but
we do not recommend making this strategy default from the observed
fresh-fork cost. [MA4706](../ma4706/PLAN.md) tests a distinct approach:
keep authenticated binary refs through fresh verification as well as
no-write decisions. This benchmark is a mixed signed fixture, not a
production traffic estimate.
