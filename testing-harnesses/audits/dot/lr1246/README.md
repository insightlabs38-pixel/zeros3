# LR1246: residual backfill needs a real second rejection

MA5034/MA5040 suggest cohort-aware selection, but not that filling
residual capacity can fix a source-limited pass. On the pinned DF123/124
owner, source selection precedes `maintFitSpace`. The byte selector
already visits every admissible live candidate, skipping oversize entries
rather than stopping. With no later rejection, each unselected live pack
was larger than the remainder when visited, and that remainder never
increased. The count prefix is saturated whenever anything is deferred.
Thus no stock-preserving append can complete an unfinished cohort in
either mode absent a later rejection or a changed candidate set. Dead
packs are free under byte pricing and already admitted if eligible.

`node lr1246/model.mjs` checks 1,720,320 finite same-tier cases
(4096 ordered six-pack size/survivor profiles, three cohort memberships,
count or byte cap, five fixed planning space budgets, four protection
labels). All six live candidates pass the same prior economics gate.
No feasible extra was found without a staging drop. Exhaustive subset
enumeration agrees with checking the residual membership of each
unprotected cohort independently. All size/stage costs are nonnegative.
The protection labels are known simulation inputs, not an engine
authority shortcut.

| Source mode | Cases | Stage dropped some stock candidates | Any feasible extra | Complete unprotected cohort |
|---|---:|---:|---:|---:|
| Count | 737,280 | 294,864 | 4,320 | 1,569 |
| Bytes | 983,040 | 278,616 | 360 | 63 |

The count/byte grids differ, and bare geometries repeat across protection
labels; these frequencies are not workload prevalence or statistical
estimates. Byte witness: source cap 76, stage headroom 9; initial ranking
uses 76 units, stage leaves a 12-source/2-stage pack. A separate 10-source/
7-stage singleton fits in the freed residual and completes its cohort,
without removing original work. In the absence of the stage rejection
it could not fit. This is a diagnostic boundary, not a production defect
or a reason to deliberately run close to the floor.

- [DINGO, OSDI 2026, §5.1](https://www.usenix.org/system/files/osdi26-athlur.pdf):
  spending spare maintenance IO is optional and can harm future overlap
  or foreground headroom. Test a no-extra-work control.
- [ArceKV, PVLDB 2026, §§3.2–3.3](https://www.vldb.org/pvldb/vol19/p958-liu.pdf):
  distinguish selecting work from completing it and accounting for
  transient interference. No RocksDB timings imported.
- [Apple ACOS, FAST 2026, §§3.3–3.4](https://www.usenix.org/system/files/fast26-baron-updated.pdf):
  ranking dead data does not itself authorize physical removal after
  grace, rebuild and durability steps. Cohort geometry and collectibility
  are separate; there is no claim to implement its erasure coding.

The modeled staging cap is fixed admission headroom analogous to
`maintFitSpace`, not the separate `MaxStageBytes` writer limit and not
actual transient disk usage. Keep MA5040's real source-capped split as
a different problem: solving it requires an explicit scheduling trade,
not an append. Hold an engine patch until a legitimate second-pass
rejection and a useful foreground/read/protection-adjusted result are
demonstrated. Do not substitute registry snapshots for existing collect
gates or relax the disk floor to make a fixture pass.
