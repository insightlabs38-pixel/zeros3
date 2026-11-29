# DF7 checkpoint

Status INTEGRATED for the opt-in authority capabilities. The study and
qualification are complete. [Report](README.md) ·
[Reproduction](REPRODUCE.md) · [Raw receipts](results/)

## Source and evidence

- `65edb52` registered OLMo FP32 weights, independent SmolLM2 BF16
  weights, and authentic Stanford rank-0 optimizer-state samples.
- `a8ba2e3` pinned the original byte extents and all sample SHA-256s.
- `25fdcbf` compared exact numeric predictors, native archive and ZN7
  candidates, and retained closure in development.
- `786b88e` froze the signed panel and introduced compact ZN7
  declarations. It retained actual used bases, gaps and auxiliaries.
- Two independent fetches and opposite run orders produced 145
  identical physical receipts and 11,940 exact signed observations.
- Mixed selection on four SmolLM2 weight samples used 4,915,200 B.
  The archive control used 5,197,824 B and won after prune.
- Stanford detached selection used 10,539,008 B versus 10,559,488 B
  for archive, with about one sixth the signed trace CPU. The
  detached last checkpoint was 81,920 B above archive after prune.
- A standalone reanchor freed far more storage for the full dependency
  choice than for the detached one at comparable write cost.

## Decision

- Retain the separately callable native detached projection and
  verified publication path with the existing on-disk format.
- Retain compact declarations as an independent opt-in. They reduced
  direct edges, with unchanged allocation where the same basis
  remained in the transitive closure.
- Keep finite catalog search, numeric residuals and horizon comparisons
  as research drivers. Full checkpoints, remaining optimizer ranks and
  production defaults are outside this qualification.
- The [campaign review](../CAMPAIGN.md) closes the authorized queue.
