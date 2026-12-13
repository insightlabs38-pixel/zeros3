# Authority record-group audit

All artifacts use the exact DF89/DF90 owner base unless noted.
These are independent patches and studies, not a merged AG bundle.

- [MA2748](ma2748/README.md) is a sealed append-buffer patch.
  [MA2744](ma2744/README.md) found allocation reductions from
  2.24 MB to 0.327 MB and 14.02 MB to 1.70 MB on native append
  fixtures, with identical group files and reopen results.
- [MA2745](ma2745/README.md) tested compaction scratch reuse and
  preserving only deciding frames. Allocation fell 66% on sparse
  and 30% on denser victims, all 12 identical, qualified separately.
  Heap delta was sampled just before append, not whole-process peak.
- A native small-record fixture saw zero-dead groups repeatedly
  rewritten because the denominator included seal/index overhead.
  MA2750 is testing the default group size and growth/tomb controls
  before recommending an exact narrower guard.
- [LR811](lr811/README.md) confirms that consecutive repetitions of an
  older group ID are not consumed by the tomb proof. Slice capacity
  98.3 KB→3.50 KB on key-local bursts, to 24.6 KB on stripes,
  unchanged for separated waves; exact native group bytes and reopens.
- [MA2746](ma2746/README.md) saved healthy-selection allocation
  by sorting only victims, but sorting pointers alone lost seven
  of eight sparse-history wall pairs. The exact tomb-only mark
  shortcut and sequence-ID alternative remain separate.
