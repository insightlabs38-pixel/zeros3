# DF53 handoff (evidence-ranked)

## Adopted contracts (zeros3.go; DESIGN.md)
| mechanism | contract | lifecycle |
|---|---|---|
| D53-D1 retained option programs | apply re-encodes a selected delta from its trial program over fresh, digest-verified bytes; the envelope digest must equal the plan and `authProveContext` decodes the record before publication; any mismatch falls back to matching | in memory, <= 32 MiB per pass, unselected options' programs dropped at apply; never persisted |
| D53-D2 predicted long-ranking trials | `rgPickSingles` is the one selection function of `verifyShortlist`; predictions only plan work (an untaken trial is dropped, a missing one is matched by `memOptsPar`); off under a work budget | per warmVerify block, compact 16 B/op, <= 32 MiB |
| D53-D3 union trials over the verify index | only when `verifyShortlist` built the union index (estimate miss) | per target, dropped with it |
Plan-cache producer kinds C D E O P R S change identity (DF45 table regenerated): one cold plan after upgrade,
which is itself the cheaper first pass measured here. No format, retention, deletion or authority change.

## Residual first-pass costs (authentic dev, candidate profile)
MatchLocal/bestNear ~27%; trial envelope DEFLATE pricing ~22%; index builds ~20% (pass 1 + pass 2 rebuild of
predicted bases); read-model search ~8%. Cold LZRC pass unchanged since DF51 (parse 65%, find 29%).

## Failed / revised
- h53 R4 FAIL: block-wide predicted trials as full `dwDcoreOp` lists (+85 MiB on three.js) -> D53-R1 compact and
  bounded; confirmed on fresh h53b.
- h53b R7 FAIL (markdown-it warm second pass 1.345x): equal work and equal CPU with GOGC=off; GC pacing from a
  first pass that no longer allocates hundreds of MiB of tables. Retained as a qualified tradeoff (PARTIAL).
- Root attempt 1: `pairCachedSet` (a P-key builder) inside `verifyShortlist` made shortlist kinds depend on the
  encoder (TestDF45ProducerMutations); removed.
- Cross-binary warm-only comparisons are invalid (plan cache keyed by build identity).

## Next discriminating experiments (DF54)
1. D53-I1: keep pass-1 tables for predicted bases within the 64 MiB admission; count builds and RSS on h53b families.
2. D53-I2: bound-based pruning of locality trials before DEFLATE pricing; regret vs exact on dev + h53/h53b.
3. D53-I5 / D42-I5: nested ZW3 whole-read schedule on the current engine (not remeasured here).
4. GC pacing of consecutive optimizer passes in one process (R7): measure a server-like loop of passes with RSS.
