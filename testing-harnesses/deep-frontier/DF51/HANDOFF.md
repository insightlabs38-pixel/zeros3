# DF51 handoff (evidence-ranked)

## Adopted contracts (zeros3.go; DESIGN.md)
| mechanism | contract | lifetime / purge |
|---|---|---|
| D51-D1 literal memo, lazy node reset | LZRC streams byte-identical to DF50 for the same input, dictionary and model | per parse segment (stamp generation) |
| D51-D2 probe-coding reuse | a record's block 0 is taken from the winning dictionary's probe coding only when block digest, block size and dictionary object match; output identical to coding it again | in memory on the staged pack's dictionary; never persisted, never on a kept dictionary, no proof role; publish verifies every record |
| D51-D3 staged trials | >= 8 probe blocks: losers on every 4th block (margin 1/32 of the estimated no-dictionary size) skip the rest; DF33's rule among survivors | deterministic; choices may differ from full trials (bytes rule R3/R5) |
Unchanged: DF47 live-cover contract and dead-first screen, DF46 cold carry, `repack -recompress` full re-encode,
formats, retention, deletion. Upgrade cost: plan-cache producers O and P change (one miss each, DF50 guard).

## Residual costs (dev and h51 profiles)
- LZRC parse+find are still ~75-85% of a first cold pass; find (chain and window loads) ~41% of LZRC.
- Dictionary trials: 22% (gnet) to 43% (JSON logs) of a first cold pass and ~55% of churn-epoch cold CPU on logs,
  because the 256 KiB probe floor exceeds a quarter of small churn batches (D51-I3).
- Exact live-cover feed: 20% of CPU on repetitive JSON whenever the dead-first screen does not refuse (D51-I2).

## Failed mechanisms (code/lifetime-cover.patch; DESIGN.md)
- Lifetime-aware COVER: survival needs windows held by >= 4 records under DF47's all-or-nothing cover; that
  costs 2-27% first-pass bytes; the bounded hybrid seldom wins and loses the dead-first screen (1.03-1.80x CPU).
- Proxy-ranked trials: shallow match finders do not make trials cheap (parse dominates).

## Qualification debt
Final engine e240c249 qualified (fast, root, authority + G1, targeted race, static). Mutant M6 (kept-dictionary
protection in staging) survives: no fixture makes stage-0 and full rankings of a kept dictionary disagree.
Cross-binary cold rewrite not exercised (compat). D47-I7 (TestDF35 test-only race) still open.

## Next discriminating experiments
1. DF52 (format): region-scoped cold dictionaries (D51-I1) so one dead window retires a region, not the family;
   needs fence, old-reader refusal, repair and remote stub evidence. Measure keep survival over 8 epochs and
   first-pass bytes against one dictionary; reuse `code/lifetime-cover.patch` for the shared-window machinery.
2. DF53 (matching): probe floor sweep for small batches on the trial matrices (D51-I3), exact live-cover feed
   speedup (D51-I2), byte-identical match finder layout (D51-I6), reuse beyond block 0 (D51-I4).
3. Carried from DF50: logical/physical split of P (D50-I1) and D50-I9/I6 were not in this batch's objective.
