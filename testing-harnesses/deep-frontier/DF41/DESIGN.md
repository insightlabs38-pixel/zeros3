# DF41 design: released starts and collection-aware re-planning

## Problem (Phase A, `raw/phaseA/`)
Authority is the verified record closure. `rgBuild` models every content a live root (namespace, history,
snapshots) names, closes over record bases, and treats any other record that names a modeled content as an outside
dependent: the content stays required and below that record's depth (`extDep`). A pruned or deleted version keeps
its record until a maintenance pass collects it. A slice that runs in between therefore keeps the record's base a
root. After collection nothing makes the family due again: the DF27 scheduler notes commits only. The state stays
until the next write to the family, or forever on a quiet key. On the F19 dev trace this is the whole +8.3% store
gap and +56% on esb-elf. Search is not the problem: from the incumbent, from a virtual all-CDC start and by
exhaustive enumeration the same bytes are found (search regret 0 B; objective -0.05% from the CDC start, read-cost
term only), and the incremental state *after collection* plans 0.3% below a from-CDC rebuild.

## Mechanism (native, `zeros3.go`)
1. **Outside-record tracking.** `rgBuild` keeps, per node, the outside records naming it (`rgGraph.extBy`).
2. **Released start.** After the search, `releaseGaps` takes each partition that has movable options and an
   outside-constrained node. `releasedSearch` runs the ordinary B7 search and group moves on a *separate*
   evaluation that starts from the chosen plan, with those nodes' outside depths lifted. The same candidates,
   component prices, current physical inventory, transition writes (MigrationWeight) and read model apply. The
   depths are restored by `defer`, and the released evaluation is discarded. It can never publish: the plan
   applied is the constrained one, and the proof at publication would reject a violating one anyway (seen with
   a mutant). A partition is reported (`OptimizeReport.blocked`: keys, records, objective gap, bytes) only when the
   released plan differs and gains at least MinGain of the partition's stored bytes.
3. **Collection-aware scheduling.** A slice hands `blocked` to the scheduler (`optSched.block`), in a table bounded
   like the family table. After each maintenance pass, `optSched.release` checks each remembered record. A record
   that no longer loads makes its families due through the ordinary `note` (settle, max delay, duty and work-budget
   rules unchanged); a present record or a load error keeps it. A family is released once per collected blocker,
   so there is no loop.
4. **Retention notes.** A history prune that removed versions notes the pruned keys, like a PUT or DELETE. This
   covers a native keep-last pass that prunes and collects a base's dependent between slices.

Nothing is persisted: on restart the whole store is due anyway (DF27). Offline `authority optimize` reports
`blocked`, so an operator can run `gc -apply` and re-plan; the CLI behaviour is otherwise unchanged.

## What was not built, and why
- **Multi-start from CDC in every partition.** It is zero bytes better on every reproduced case. The B7 search
  already has an incumbent-independent arborescence start.
- **Ignoring outside records the optimizer believes unreachable.** The optimizer does not enumerate every root
  that gc honours (multipart, journal, in-flight). Collection, with its pins and gates (DF39), stays the only
  authority on reachability.
- **Cold-aware pricing.** It flips 3 of 52 decisions, worth 8.6 KB (`IDEAS` D41-I3).
