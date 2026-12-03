# F17 state

- Batch: F17 Global optimization and cross-mechanism synthesis
- State: **active** (claimed 2026-12-03T23:36:16Z)
- Run token: ca4973afde1e92bc1ad323e01467d819
- Lease-until: 2026-12-04T00:37:56Z (45 min, renewed at checkpoints)
- Audit branch tip at claim: 1500a5f (F16 close: LIMITED)
- Predecessor: F16 closed LIMITED at 1500a5f (terminal close verified on remote)
- Primary source pin: 89cf2f4 (DF29 close, DF29_EFFECTIVE), newest closed development batch
- Development state at claim: research/next f412033 (DF30 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F16 closed. Coordinator assignment: F17 only, no successor claim; owner away.

## Next step
Track A: finish bin/mix matrices, decode-verified eval of key assignments, multi-dictionary writer patch and base-binary
read check. Track B: build the baseFilter research engine and run the units scenario (npmA). Then RECONCILIATION.md.

## Progress
- 2026-12-03T23:36:16Z: claim.
- 23:44Z: holdout selection frozen in HOLDOUT.md before any holdout fetch; dev panel fetched (code/fetch_f17.py).
- 23:52Z: Track A dictionary-assignment cost matrices and exact facility-location solves on jsonA and npmA
  (raw/ctx-matrix.jsonl, raw/ctx-solve.jsonl; model totals, decode-verified eval pending). npmA: exact optimum over
  the candidate set (9 dictionaries) 2,967,497 B vs one COVER pack dictionary 3,180,744 (-6.7%) vs engine sampler
  3,463,072 vs none 3,777,386. jsonA: 449,581 vs 469,318 (-4.2%), almost all from picking the best single dictionary.

## Decisions made while the owner was away
- Primary baseline 89cf2f4 (DF29 close). DF30 heads are provisional and are not used as a baseline.
- Track A records are distinct CDC chunks of a family in SHA order (the order tier rebalance packs them), so a
  family stands for one 64 MiB cold pack; dictionaries are 32 KiB (packDictMaxBytes) unless a sensitivity lane says so.
- The exact oracle is exact over the candidate dictionary set only (none, engine sampler, COVER, per-extension,
  k-means rounds); it is labeled that way everywhere. Optimality over all possible dictionaries is not claimed.
- Track B uses a research-only hook (baseFilter) in a detached worktree; it disables the plan cache, so all
  Track B lanes run with ZEROS3_PLAN_CACHE=off for a matched comparison.
