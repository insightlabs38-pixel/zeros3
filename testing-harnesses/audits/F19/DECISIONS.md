# F19 decisions and production gap

Source `195bb29` (DF32). "Dev" and "holdout" as in HOLDOUT.md; rules H1-H6 were frozen and pushed (5b819a3) before
the holdout was fetched. Two arms ran after the holdout and are labelled exploratory (F19-009 exclusion, F19-003
repair). Bytes are the store's final allocation after the CDC-only drain (`noopt`) or the full drain; CPU is process
user+system time; retained = (S0 - S) / (S0 - Sopt). Dispositions are research recommendations; nothing here assigns
implementation authority.

## Decision table

| mechanism | actual benefit (measured) | complete costs | conditions | evidence level | alternatives | disposition |
|---|---|---|---|---|---|---|
| **Gate-settled family exclusion from the deferred pass** (F19-009, F19-I006) | Holdout optimize 0.84x CPU (mean of 3 runs, 20.3 -> 17.0 CPU-s), wall 10.1 -> 8.5 s, identical plan and bytes (= Sopt), reads exact | A per-key resemblance verdict kept from arrival; scope list per pass (existing DF27 mechanism); no saving where nothing qualifies (dev: within run-to-run noise) | Families whose every overwrite is unrelated (resemblance < 0.05) | Post-hoc exploratory on 2 splits | Benefit-aware budgeting (F19-I014) | **DEEPEN** (fresh holdout with more large non-delta binaries; per-key verdict store) |
| **Arrival resemblance sketch** (F19-005, F19-I004) | Separates unrelated overwrites (0) from versions (>= 0.117); predicted zero deferred benefit on swc-node correctly | 3.0-3.5 ms/MB unfused (about half the PUT CPU for large objects) | Needs the predecessor's sketch kept per content | Dev + holdout (H4 FAIL as written: it also gated swc-node, which has no benefit) | Chunk-overlap bound (refuted) | **DEEPEN** (fuse into the CDC gear pass, F19-I015) |
| **Arrival-time reverse delta, deferred worker** (F19-001, F19-I001) | 45-62% of the deferred benefit published at arrival; holdout 0.17x, dev 0.80x the deferred CPU | Removes no later work: total CPU 1.19x (holdout) to 1.78x (dev) of store-then-optimize; can lock in (ng-mjs +47% planned) | Same-key histories; gated | Dev + holdout (H1 PASS on a 1.05 MB benefit) | Store-then-optimize (today); epoch passes | **HOLD** until settled-content bookkeeping exists (F19-I006); then **DEEPEN** |
| **Inline (pre-ack) ingest-time delta publication** (F19-004, F19-I007) | Same bytes as the deferred worker | 0.1-3 s per 1-10 MB version on the ack path vs 0.4 ms PUT p50 | - | Dev + holdout latency receipts | Deferred worker after the CDC commit | **REJECT** |
| **Re-root every retained version at arrival** (F19-006, F19-I002) | Up to 98-100% without pruning | 1.24-2.25x the family's deferred CPU, grows with history; 37-48% and +70% lock-in with pruning | Short histories, no pruning | Dev + holdout (H6 FAIL) | Arrival reverse delta | **REJECT** as a default |
| **Arrival forward delta** (F19-008, F19-I003) | 55% on dev | 0.93x CPU; current version delta-coded | - | Dev | Reverse delta | **REJECT** |
| **Eager epoch passes (DF27 analog)** (F19-007, F19-I005) | Best online curve: dev 76%, holdout 97.7% | 2.15x / 1.25x deferred CPU before the later pass; CPU on zero-benefit families; lock-in | Serve-time maintenance | Dev + holdout | Gate + exclusion; re-plan from CDC | **DEEPEN** together with F19-009 and F19-I009 (affects the shipped DF27 scheduler) |
| **Re-plan from CDC beside the incumbent / lock-in repair** (F19-003, F19-I009, F19-I008) | Removes the lock-in: revert -all + optimize ends at Sopt on both splits (dev 43.88 -> 40.46 MB); incremental planned bytes are 47-77% above from-CDC on locked families, but 4-11% below on others, so "better of both" beats either | Today: a from-scratch pass (dev 48.6, holdout 23.2 CPU-s); inside the optimizer: one more search start per partition (not built) | Stores maintained incrementally, especially with keep-last pruning | Dev + holdout + repair arm | Prune repair (F19-I008), cheaper and narrower | **DEEPEN** (handoff to the optimizer track) |
| **Benefit-aware pass budgeting** (F19-010, F19-I014) | Not built; holdout npmB uses 62% of the CPU for 11% of the benefit | Benefit estimate per family | Collections, non-delta binaries | Per-family cost map | Work budget (DF27) | **DEEPEN** |

## Serious alternatives considered
1. **Write-time capture vs avoidance.** The prompt's core question is whether arrival-time representation avoids
   later work. In DF32 it does not (H2 PASS as predicted, F19-002): every pass re-plans every in-scope content, so
   arrival work only moves the benefit earlier and adds CPU. The one lever that avoided work is an arrival
   verdict that removes contents from the later pass (F19-009), not an arrival encode.
2. **Online incremental vs offline from scratch.** Incremental states are path dependent in both directions
   (F19-003). The offline pass cannot leave an incumbent's local optimum; revert + optimize can. A production fix
   belongs in the optimizer (evaluate both starts), not in the write path.
3. **Inline vs deferred.** Inline publication is refuted by latency (F19-004). The engine already has the right
   pattern (`repAfterCommit`'s bounded deferred pool, CDC always a correct read).

## Production gap
Nothing here is ready to integrate. F19-009 needs a fresh confirmation and a persisted per-key verdict; F19-I009 is
an optimizer change with its own qualification. F19-011 (F8-002 HIGH) remains open and needs the owner's decision.
