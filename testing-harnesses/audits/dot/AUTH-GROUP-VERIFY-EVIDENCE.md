# Authority group reload and verification evidence

Current reusable patches: [grouped audit handoff](AUTH-GROUP-AUDIT-HANDOFF.md).

- [MA2769](ma2769/README.md): 108 exact stock, combined and
  placebo replays confirmed a 21–28% grouped-reload allocation
  saving; larger controls improved beyond the placebo.
- [MA2766](ma2766/README.md): scratch reuse saved 23–30% within
  group verification, but at most 2.6% on the real whole-store
  controls. Check whole verification at realistic group widths.
- [MA2767](ma2767/README.md): per-shard sort removal and quicker
  legacy digest checks matched lists but did not hold native
  performance. Keep stock listing.
- [MA2771](ma2771/README.md) seals the reload-only allocation
  improvement separately from MA2770. It keeps the format,
  checks and per-file verification path unchanged.
- [MA2772](ma2772/README.md) established material whole-verify
  allocation savings on a real 56,832-frame history:
  about 15% shallow and 17% deep, exact across all runs.
- [MA2773](ma2773/README.md): extent and decoder reuse are
  independent; together they cut historical whole-verify
  allocation 26–31%. Smaller real whole-verify gains remain
  about 1%; decoder-only is not recommended.
- [MA2775](ma2775/README.md) seals bounded whole-verify extent
  reuse independently. Exact default-width historical report,
  signed reader, race and both Linux builds passed.
- [LR816](lr816/README.md): a CRC residue shortcut saves only
  about 0.53 ms off the history's checksum-only budget. Keep both
  production checks rather than adding another verifier path.
- [MA2776](ma2776/README.md) confirms the large-history
  combined allocation win but misses the light libarchive
  whole-verify gate. Retain MA2775 alone; repeat with placebo.
- [MA2778](ma2778/README.md) streamed exact seal equality without
  reducing any physical read or validation. Combined with
  extents it saved 30–35% whole-history allocations. Exact-owner
  composition and light controls still matter.
- [MA2779](ma2779/README.md) did not clear the original decoder
  light-holdout concern. Extent-only remains selected.
- [MA2781](ma2781/README.md) matched all 150 clean/native placebo
  replays: whole-history allocation decreased 30–35%, and both
  clean forms passed the light and signed gate. Seal the combined
  path instead of the generic decoder trial.
- [MA2782](ma2782/README.md) independently seals extent and
  streaming seal comparison together. Both reads and full
  validation stay. Use the bundle instead of MA2775.
