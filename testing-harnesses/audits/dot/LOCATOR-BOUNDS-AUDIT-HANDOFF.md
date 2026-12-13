# Exact resident locator-bounds audit

Owner pin `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`, engine
`fdb3c553890488ad1c9da2f38c94a96513e60944`. No owner branch
writes. Experimental packing is resident-only and uses unchanged
fingerprints, file format, row validation and duplicate selection.

- [LR815](lr815/README.md) modeled exact base/byte endpoints
  with dense fallback for overfull groups; at 1M power-of-two
  rows it projected 0.72 MB less boundary memory.
- [MA2768](ma2768/README.md) ran real 262K/524K pack cohorts:
  retained run index estimates dropped 22–23%; open allocations
  increased slightly (0.6–1.2%). Fetched row counts, outputs
  and file bytes exact. Point gains were promising; some batched
  controls regressed mildly, using a diagnostic stock arm.
- Next compare exact owner, identical owner placebo, and a small
  branchless layout on the same immutable native fixtures.
  No disk savings or product change established.
- [MA2774](ma2774/README.md) used separate exact-owner and
  candidate builds plus a byte-identical owner placebo.
  The 24-byte branchless layout saved about 20% retained memory
  and passed the gate; the original 20-byte layout failed the
  large mixed-hit batch-CPU gate. Holdout qualification follows.
- [MA2777](ma2777/README.md) confirms the direct constructor
  lowers opening allocations and saves ~20% retained memory,
  including on an untouched archive-derived holdout. The large
  30%-hit batch CPU gate still misses. No default selection.
- [MA2780](ma2780/README.md) compared hoisted and fused batch
  lookups against same-binary original and exact-owner placebo.
  Both failed the large mixed CPU gate. Retain stock lookup;
  archived candidates remain reproducible.
