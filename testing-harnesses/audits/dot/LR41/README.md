# LR41: Plan-known matching-index reuse at a fixed budget

**Verdict: PROMISING for rebuild and allocation reduction, not a default speedup.** DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`. Ten full primary PDFs, 243 pages, six additional works beyond LR38. LR38 studied candidate generation; this unit uses the finalized plan during publication and leaves generation untouched.

| Native qualifying fixture | Stock 48 MiB builds | Stock 96 MiB builds | Guarded plan advice, 48 MiB |
|---|---:|---:|---:|
| Text wide | 267 | 234 | 213 |
| Ladder wide | 343 | 314 | 286 |
| Binary wide, held out | 407 | 375 | 346 |

This is the **resident index** budget, not process peak memory. The 96 MiB control preserves the same 48 MiB generation seed. Plan, prepared schedule, reads, complete serialized records and reopening match. Union build counts were unchanged. DF32 fell below the activation threshold; fanout already had zero index rebuilds.

## Five paired native timing runs

| Lane | Apply process CPU ratio | Apply elapsed ratio | Cumulative apply allocation |
|---|---:|---:|---:|
| text-wide | 1.11 (0.93–1.38) | 1.03 (0.89–1.61) | +7.5% lower |
| ladder-wide | 1.07 (0.82–1.36) | 1.05 (0.89–1.16) | +6.8% lower |
| binary-wide | 0.95 (0.91–1.20) | 1.18 (0.94–1.33) | +8.1% lower |

No general CPU or elapsed-time improvement follows. Mixed repeats and a measurable resource win are reasons to keep the prototype separate, not enable it by default. Total allocation is cumulative rather than peak memory. The future prototype consumed the complete planned single-index forecast on 15 of 15 apply runs; guarded diagnostics and the 96 MiB comparisons are separate qualification lanes.


- **Bound and policy selection.** Sequential 48 MiB LRU replay built 266/343 indexes on text/ladder; a feasible interval-density schedule built 209/273. The ceil of the exact fractional lower bounds is 208/272. These are model bounds on a known tape, not native speed estimates. 520 tiny oracle cases checked integrality and fractional direction; no online cost model is shipped. A coarse build-time proxy fitted on text/ladder had about 28% median absolute relative error on binary, so occupancy and modeled expense are reported separately from measured process CPU.
- **Phase robustness.** A rotated prediction preserved all key counts yet made the unguarded phase-reversal model up to 1.97× stock weighted cost. A 64-position lag brake reverted those 40 cases to stock. Other stress lanes can still regress under the brake; it is not a competitive guarantee. Guarded native outcomes remain exact and keep near the unguarded build counts.
- **Union rejected as a general memoization target.** Across 213 selected ordered union builds only one full combination repeated, and none had a shape-compatible leading table already resident at apply start. Neither single-index advice nor that negative check rules out sharing rolling hash work separately.
- **Qualification.** Whole/ranged native verification, byte-exact serialized authority records and repeat after reopen, dedicated budget/unknown/lag/race controls, active binary-wide native race, bridge/cancel checks, vet, standalone builds, and exact Git patch replay. The retained-plan control kept advice off in text and DF32. None of the patches were applied to the engine on a protected branch. No full root suite or live deployment.

[Sources](SOURCES.md) · [Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Guarded patch](patches/guarded.patch) · [Next](NEXT.md)
