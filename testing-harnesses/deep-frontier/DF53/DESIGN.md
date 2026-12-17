# DF53 design: one anchor index per base per pass

## Where first-pass optimizer CPU went (Phase A, incumbent b79f37c7)
Anchor-index construction (`dwDcoreBuildIndex*`, `insertM`) is a random-access insert of every sampled position
into a table about 30x the base (8-byte slots, load <= 1/2). The incumbent built the same single-base index
several times per pass:
| site | DF39 seed 1 (synthetic) | dev npm histories (authentic) |
|---|---|---|
| warmVerify (DF43 base-major, once per base per block) | 3.9 s cum of 11.9 s | 2.7 s of 27.7 s |
| apply: `prepareDeltas` -> `encodeBlob` -> 48 MiB cache | 2.8 s (80 selected deltas) | part of 5.9 s |
| long rankings (> Candidates): `memOptsPar` -> 48 MiB cache, LRU over 4 bases with room for ~3 tables | - | 5.9 s, 405 builds |
| union sets: `verifyShortlist` estimate, then `memOptsPar` trials | - | ~1 s |

## Mechanisms (all exact: same options, same plan, same records)
- **D53-D1 retained option programs.** Each trial's match program is kept on its option as 16-byte operations
  (copy: base slot, offset, length; literal: length only), within 32 MiB per pass (past it: not kept, matched as
  before). Apply expands it over the freshly read, digest-verified target (literals are the target's own bytes),
  re-encodes, and requires the envelope digest planned; the record is then proved by decoding (`authProveContext`)
  before publication, as before. A program that does not tile the target, reads outside a base, or does not
  reproduce the envelope is dropped and the option is matched again (never published from it). Nothing persists.
- **D53-D2 long-ranking trials base-major (D43-I4).** `verifyShortlist`'s choice of singles is now the pure
  function `rgPickSingles` (ranking, estimates of the first `rgVerifyWidth` candidates, no-base estimate). After
  warmVerify's pass (verify estimates), `predictSingles` evaluates it from those estimates and the plan cache's
  without side effects, and `warmPass` matches the predicted singles' trials in a second base-major pass: one
  private index per base, the verify program reused as the locality-0 trial. Prediction is not trusted: a trial
  `memOptsPar` does not find is matched there, so a wrong prediction costs work, not a different option. Skipped
  when a work budget is set (spending order would matter). Unused predictions are dropped with their target.
- **D53-D3 union trials over the verify index.** When `verifyShortlist` accepts a multi-base set it has just built
  the set's union index (same bases, order and parameters as `memOptsPar`'s): it matches the set's trials there.

## Memory
Programs: <= 32 MiB per pass (dev: a few MiB). Predicted trials hold the same target bytes the DF43 trials hold
(block <= 64 MiB of targets). Index tables still pass the DF43 admission (64 MiB in flight). Peak RSS fell
because ~400 transient 16-32 MiB table allocations per pass are gone.

## What did not change
Planner inputs, rankings, estimates, budget semantics, options, solver, apply order, proofs, formats, plan cache
producers (no producer identity change: no new cache keys or encodings), retention, deletion.

## Residual (candidate pass, authentic dev; DF54)
MatchLocal (`bestNear`) ~27%, trial envelope encoding (DEFLATE of literal frames, every trial) ~22%, the
remaining builds (each base once per block in pass 1 and again in pass 2) ~20%, read-model search ~8%.
