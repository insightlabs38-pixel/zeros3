# LR819 · Lifetime separation has an oracle gap, not an adopted policy

On nine paired extents/authority traces, future-aware placement of
already-deciding survivors cut modeled active copy bytes 67–69%
versus the spotless-only baseline. Its final modeled disk ranged
from 1.5% lower to 2.7% higher, with up to two additional live
groups at peak and 167–186 tombs on the stable-hot cohorts.
This is a hindsight diagnostic, not a deployable saving or a
bound on all possible policies.

Simple recent-update intervals had no split on uniform traces,
copied within ±1.7% of baseline on every workload, and retained
3% more disk on two stable-hot seeds. Exact final live keys and
generations matched; no format, writer stream, or default changes.
It is worth looking for a stronger online signal, but a recent
interval alone does not recover the oracle’s gain.

[Design sources](PLAN.md) include the FAST 2027 MINOS
prepublication and the FAST 2026 DOGI paper. Reproduce via
`node lr819/model.js` and the paired `node lr817/model.js`.
