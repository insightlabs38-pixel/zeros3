# DF87 memory audit addendum

Official source: research/next at 3031590e6. The exact Go/module root and
engine match the earlier preview (MA2541). All work below lives on
audit/dot and does not change the official branch.

- **Invalid mask:** [MA2548](ma2548/README.md) keeps no mask on a clean
  pass and one bit per tracked chunk when errors do exist. Healthy
  120,000-object fixture, mask boundaries and native deliberate-damage
  equivalence passed. [MA2545](ma2545/README.md) separates method memory.
- **Issue ledger:** [MA2543](ma2543/README.md) favors the existing
  ordered dense layout allocated only on the first actual issue.
  Sparse sorting is not selected because the dense-error case regressed.
- **Member join:** [MA2547](ma2547/README.md) avoids growth copies
  using the exact worker-block total, with a read-only single-block
  bypass. Native proof and wall controls are separate.
- **Read slots:** [LR747](lr747/README.md) derives residency intervals
  from the exact published plan. [MA2553](ma2553/README.md) checks the
  independent bounded-window invariant. Reused plans require separate
  machinery; the narrower one-use candidate in MA2552 is not shared
  across differing schedules.

Native follow-through: [MA2544](ma2544/README.md) reduced the tested
120,000-root whole-object phase from 16.128 to 13.244 MB allocated,
with exact reports and damage/race checks. [MA2550](ma2550/README.md)
confirmed the allocation improvement over repeated real 3,073-root
proofs; complete-phase wall time did not reliably change. The slot
model found 414→17 logical intervals in an authentic stored release
cohort, a narrower one-use ring opportunity (LR747/MA2552).
