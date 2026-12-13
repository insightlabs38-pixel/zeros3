# DF89/DF90 audit handoff

Read-only owner base: research/next
`690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd` (engine `fdb3c553…`).
This branch keeps portable patches and measurements, not an owner merge.

## Tested integration order

1. [MA2667](ma2667/README.md): seven selected DF88 fixes rebased onto
   the integrated owner engine, called from directory/point sync,
   replication, verification and remote-close tests. Output `40d7acc3…`.
2. [MA2676](ma2676/README.md): follow with the bounded-memory addon.
   It combines restore digest age, raw bundle scratch and catalog
   scratch; output `54f01f57…`. 15 focused, nine race and two Linux
   builds passed, including four concurrent churn-catalog scans.
3. [MA2682](ma2682/README.md): add bounded import-proof copy reuse and
   sparse namespace projections. Output `f49307ea…`; 12 focused checks,
   seven race checks, both Linux builds, real pre-projection and dense peers.
   [MA2679](ma2679/README.md) measured 6.1–8.2 MB fewer allocations
   per healthy bundle replay while preserving private repair bytes.

Apply on the pinned hash with zero fuzz and run the relevant existing
owner suite before integration. These are focused checks, not a full suite.
No source, tests, or commits on an owner branch were changed by this audit.

## Experimental findings and exclusions

- Use existing [incremental projection](ma2673/README.md) when its
  semantics fit. It needed 164 B of control bodies for the warm equal-root
  case. The experimental identity wave is not a better default.
- [MA2674](ma2674/README.md) makes sparse projection cold builds cheap
  without allocating both dense and sparse representations at crossover.
  Branch replies need the warm-path check; [MA2677](ma2677/README.md)
  found that unconditional pre-sizing can hurt dense cases.
- [MA2675](ma2675/README.md): actual packed page reads and compaction can
  improve physical metadata cost, but sealed packs alone retained garbage.
  [MA2678](ma2678/README.md) proved process-exit ordering in a scratch
  prototype, not device power-loss or migration.
- The tested [remote prefetch rewrite](ma2664/README.md) did not hold a
  robust improvement on the signed archive holdout; it is not selected.

- [MA2683](ma2683/README.md) and [MA2685](ma2685/README.md) remain
  separate, with a wide compact-manifest timing caveat.
