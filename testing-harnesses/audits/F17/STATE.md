# F17 state

- Batch: F17 Global optimization and cross-mechanism synthesis
- State: **active** (claimed 2026-12-03T23:36:16Z)
- Run token: ca4973afde1e92bc1ad323e01467d819
- Lease-until: 2026-12-04T01:05:47Z (45 min, renewed at checkpoints)
- Audit branch tip at claim: 1500a5f (F16 close: LIMITED)
- Predecessor: F16 closed LIMITED at 1500a5f (terminal close verified on remote)
- Primary source pin: 89cf2f4 (DF29 close, DF29_EFFECTIVE), newest closed development batch
- Development state at claim: research/next f412033 (DF30 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F16 closed. Coordinator assignment: F17 only, no successor claim; owner away.

## Next step
Track B: ts-js oldest-half deletion; record findings; freeze acceptance for holdout (H17-ver lodash releases).
Track C screen. Write the research patch file. Track A: bin/mix
results, decode-verified eval, multi-dictionary writer patch. Then RECONCILIATION.md.

## Progress
- 2026-12-03T23:36:16Z: claim.
- 23:44Z: holdout selection frozen in HOLDOUT.md before any holdout fetch; dev panel fetched (code/fetch_f17.py).
- 23:52Z: Track A dictionary-assignment cost matrices and exact facility-location solves on jsonA and npmA
  (raw/ctx-matrix.jsonl, raw/ctx-solve.jsonl; model totals, decode-verified eval pending). npmA: exact optimum over
  the candidate set (9 dictionaries) 2,967,497 B vs one COVER pack dictionary 3,180,744 (-6.7%) vs engine sampler
  3,463,072 vs none 3,777,386. jsonA: 449,581 vs 469,318 (-4.2%), almost all from picking the best single dictionary.
- 00:05-00:30Z: Track B on the real engine (code/zeros3_f17_life_test.go, raw/life-dev.jsonl). npmA: the optimizer made
  26 deltas, all inside one package (0 cross-unit; first counts said 26 because OptimizeChange.Bases carries 6-byte SHA
  prefixes); after deleting half the packages the packs equal a fresh store of the survivors (1,048,576 vs 1,052,672);
  the remaining gap is the visibility journal (F16-004). jq-ver with each release its own object, delete the oldest half
  (hub 3.4.1 among them): store stays 172,032 B vs 147,456 for the survivors optimized fresh (+16.7%); the next optimize
  pass plans nothing (objective 327,498 = current) while the engine's own exact oracle on the same 5-node partition finds
  277,071 (-15.4%), the fresh layout. Cause: the arborescence start treats the dead base as a required vertex and ignores
  the depth bound; the repair falls back to current options. Research start (pin-free + depth-feasible re-hang) plans
  282,042 and realizes 155,648 B (closes 90% of the objective gap, 67% of the allocation gap).
- 00:30-00:50Z: rolling retention (dev2: 18 jquery and 16 vue releases as separate objects, keep the newest 4, eager
  optimize each epoch; raw/roll-dev2.jsonl). Sum over epochs vs the clairvoyant (window optimized fresh each epoch):
  jquery base alloc 1.073x / objective 1.032x, research start 1.052x / 1.001x, exact per-partition selection
  (Algorithm=oracle) 1.055x at 8.6x the CPU; vue base 1.082x / 1.056x, research start 1.098x / 1.027x (better
  objective, worse bytes: path dependence moved to epochs 12-13). DF27 lifecycle on caniuse-json alone (GNU sed is
  unreachable here, HTTP 403): eager 1,069,056 vs bounded 1,064,960, no path dependence; research start neutral.

## Decisions made while the owner was away
- Primary baseline 89cf2f4 (DF29 close). DF30 heads are provisional and are not used as a baseline.
- Track A records are distinct CDC chunks of a family in SHA order (the order tier rebalance packs them), so a
  family stands for one 64 MiB cold pack; dictionaries are 32 KiB (packDictMaxBytes) unless a sensitivity lane says so.
- The exact oracle is exact over the candidate dictionary set only (none, engine sampler, COVER, per-extension,
  k-means rounds); it is labeled that way everywhere. Optimality over all possible dictionaries is not claimed.
- Track B uses a research-only hook (baseFilter) in a detached worktree; it disables the plan cache, so all
  Track B lanes run with ZEROS3_PLAN_CACHE=off for a matched comparison.
