# F17 reconciliation

## Baselines
- Source pin **89cf2f4** (DF29 close, DF29_EFFECTIVE), the newest closed development batch at claim. DF30 heads on
  research/next (f412033 at claim) are provisional and are not used. Main 2ac9cab, unchanged.
- Predecessors read: F14 synthesis (LIMITED; development queue DF29 remote safety, DF30 optimizer proportionality),
  F10 (plan cache, write pricing), F12 (optimizer proportionality plan), F15 (LIMITED; cold dictionary context),
  F16 (LIMITED; per-object metadata and journal), DF27 (scheduler), DF28 (convergence), DF29 (codec paths).

## What changed since the F14 priorities, and what is already solved
- DF27: online `serve -maintenance optimize` is safe; it failed its CPU rule (0.97x eager) and, on held-out, its
  final-store rule (bounded 4.98 MB vs eager 4.33, 1.150x): **plans are path-dependent** (DF27 README). Not redone.
- DF28: optimizer and plan cache made cheaper with identical plans; not redone.
- DF29: LZRC at liblzma parity, parallel block decode, LZRC delta frames; decoder speed is not an F17 question.
- DF30 (provisional, in flight): scope-proportional slices, deterministic objective, fixed transition write price
  (F10-005, F10-007, F12-003). F17 does not duplicate this; Track B uses the CLI-default policy as DF30 will see it.
- F15: the cold dictionary's *selection* (COVER, F15-I001) and *size* (F15-I005) are known gains. F15 kept the
  one-dictionary-per-pack structure; F17 asks whether the *assignment* of records to contexts is a separable choice.
- F16: per-object metadata (F16-001, ~850 B/object) and the never-compacted journal (F16-004) dominate small-object
  stores. F17 measures what lifecycle (deletes) does to those terms rather than re-deriving them.

## Strongest measured cost terms (absolute, from receipts)
| term | where it shows | size |
|---|---|---|
| single cold dictionary per pack, chosen by sampling | Track A dev, raw/ctx-eval-dev.jsonl | engine 3,463,072 vs exact 2,967,497 B on npmA (-14.3%); COVER alone gets 8.2% of that 14.3% |
| dictionary *assignment* (one vs several contexts per pack) | same | COVER 3,180,744 vs exact multi-dict 2,967,497 (-6.7%) |
| dead base kept by the optimizer after deleting releases | Track B dev jq-ver, raw/life-dev.jsonl | 172,032 vs 147,456 B (+16.7%); planned = current while the exact oracle is 15.4% lower |
| journal after deletes | Track B holdout H17-npm, raw/holdout/life.jsonl | 1,806,336 of 4,456,448 B (41%); packs equal a fresh store |
| online vs clairvoyant rolling retention | Track C dev2, raw/roll-dev2.jsonl | sum alloc 1.073x (jquery), 1.082x (vue) |
| plan cache after retention | F10-006 (not re-measured) | 9-13x the authoritative store |
| write pricing | F10-005 (not re-measured; DF30 in flight) | 2.5x planned |

## Rejected as redundant or low value here
- Re-tuning DF17 survivor weight, DF24 memo cache or DF27 scheduler knobs (mission excludes; DF30 covers pricing).
- Decoder micro-optimization (DF29), journal compaction design (F16-I012 already PROMISING with measurements).
- A general joint MILP over every layer: not tractable or falsifiable at this scale; F17 builds exact oracles for
  two restricted problems instead and checks whether cheap rules reach them.

## Research questions chosen (hypothesis; what would reverse it)
1. **Track A, context assignment as facility location.** H: letting a cold pack hold several dictionaries and
   assigning each record its best one (a known UFL) beats one COVER dictionary by >= 3% on mixed and npm packs, and
   a cheap rule gets within 1.5% of the exact optimum. Reversed if holdout km16 >= 0.97x COVER or the
   decode-verified totals drift from the model.
2. **Track B, dependency lifetime.** H: the optimizer treats a base left behind by deletion as sunk and keeps
   building on it; a start that may not base on non-live nodes closes the gap. Reversed if the defect does not
   reproduce on held-out data or the research start regresses any step.
3. **Track C, online vs clairvoyant retention.** H: eager per-epoch optimization under rolling retention stays
   within a few percent of re-optimizing each window from scratch; the exact per-partition oracle bounds how much a
   better search could recover. Reversed if the clairvoyant gap exceeds 10% or the oracle closes most of it.
4. **Serious alternative (mission rule):** representation-free assignment (multi-dictionary packs need no format
   change because records already name their dictionary by digest) versus the current one-context-per-pack
   architecture; and a pin-free arborescence formulation versus the current incumbent-anchored search.
