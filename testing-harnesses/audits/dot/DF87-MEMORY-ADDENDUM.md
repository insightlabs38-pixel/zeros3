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

[MA2552](ma2552/README.md) now independently qualifies the one-use
ring: 862 actual distinct reads used one serial slot or six with
three workers, and late physical errors matched the stock proof.
Retained reads use the old path. Future candidates can expose the
measured sparse repeat profile (LR748) and, separately, encode
one-use plan ordinals/counts implicitly. Removing dense executor
arrays does not itself remove the existing plan's stored sequence.

**Sealed conservative handoff:** apply the [MA2557 patch](ma2557/README.md)
over sealed [MA2549](ma2549/README.md). The identical unstamped logic
passed all seven focus groups and three race groups in [MA2556](ma2556/README.md);
MA2557 refreshed only generated metadata and passed compiled producer
identity and both Linux builds. [MA2554](ma2554/README.md) is a separate
optional ring for sparse reused reads backed by native late-error tests.

**Optional second sealed add-on:** [MA2567](ma2567/README.md) applies
over MA2557. On the native 120k-object store, [MA2566](ma2566/README.md)
measured 232.2→195.2 MB cumulative allocations across complete deep
Verify with identical reports, six focus and five race groups.
The checksum and index-removal layers do not replace any physical
proof. An isolated process peak follow-up is separate.

[MA2568](ma2568/README.md) independently measured process peak with
one execution per trial and identical complete report SHA. For
120k roots, the two 3,000 MiB soft-limit stock medians were
184.5/185.8 MiB RSS versus 164.6 MiB combined; at a 192 MiB soft
limit the medians were 178.3/186.2 versus 161.1 MiB, with some
individual overlap. These are process measurements, not a memory
bound for arbitrary stores.
