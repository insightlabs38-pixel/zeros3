# DF80/DF81 audit handoff
Pinned parent `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Audit artifacts only. No release branch or format default changed.

## Qualified and portable
- [MA2036 combined patch](MA2036/README.md): use one patch for
  the ten changes from MA2012, MA2019, MA2024, MA2034 and MA2035.
  Signed paths exact; 23 focused, 22 race, both Linux builds and
  fresh-checkout preparation. Source stamp regenerated as a unit.
- [MA2040 old-file eviction](MA2040/README.md): independent
  bounded directory cleanup on overfull reopen; native race/builds.
  [Real signed holdout](MA2044/README.md): prior 4096 files,
  3.32–3.36 s to 65–69 ms, exactly the same evictions and remote GET.
  This fixture deliberately opens at twice its configured budget.
  [MA2045](MA2045/README.md) qualifies it on top of MA2036.
- [MA2039 checkpoint tool](MA2039/README.md): exact receipt reuse
  across new compiler scratch names, not a keep-alive or a scheduler.

Do not apply two versions of overlapping production components.
Separate patches carry their own producer identity. Regenerate that
identity when composing, even when implementation hunks are disjoint.

## Preserve as experiments
- [MA2026 scoped verification admission](MA2026/README.md) reduced
  writes under real archive pressure and preserved serving cache.
  Not all auxiliary authority paths scoped yet, no default.
- [LR647 historical promotion](LR647/README.md) and
  [LR654 scoped copy](LR654/README.md) cut placement traffic, exact
  protected backup restored; normal serving read-ahead stays enabled.
- [LR649 grouped full restore](LR649/README.md): robust dense GET
  reduction, mixed timing on a shared cap and no default change.
- [MA2038 aligned cache](MA2038/README.md): 11–12% less ext4
  allocation on signed ranges. [MA2041](MA2041/README.md) tag memo
  removed calls but no consistent warm latency improvement.
- [LR661/662](LR661/README.md): fine slabs enable partial reclaim;
  scan protection mattered more for modeled hot hits.
- [MA2022](MA2022/README.md): shared hedge helped independent
  delays, not correlated. [LR651](LR651/README.md) and
  [LR653](LR653/README.md): no base-sampling or reuse default selected.
