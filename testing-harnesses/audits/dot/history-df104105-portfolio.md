# DF104/105 history work: integration shortlist
Pinned source b82b981af56f90bbc8201e3eb055948b738b2ffa,
engine blob 379e2843c58b26c3a97af3799f458a923bb302ab.
All outputs below are audit/dot artifacts, not upstream edits.

- [MA3614 bounded versions CLI](ma3614/README.md):
  [exact forward patch](ma3614/sealed-df104-105-bounded-large-version-cli-output.patch).
  Independently verifies exact text and JSON over 4,102 real
  versions. [MA3604](ma3604/README.md) measured formatting
  allocation, not decoder or whole-process memory.
- [MA3620 retention selection](ma3620/README.md):
  [exact forward patch](ma3620/sealed-df104-105-bounded-history-prune-selection.patch).
  No copied pointers on ordinary prefix selections, old
  sequence-order fallback, strict cutoff, shared root safety.
  The plan still returns every requested version receipt.
- [MA3618 memo invalidation](ma3618/README.md): cold path
  and disjoint cache no-ops avoid per-version digest copies;
  immutable generation retry and temp-store prune tested.
  [MA3628 exact clean patch](ma3628/sealed-df104-105-bounded-prune-memo-eviction.patch) passed replay/race and both architectures.
- [MA3624 binary metadata projection](ma3624/README.md):
  strongly positive when almost everything is protected;
  half-by-date is negative. MA3630 tests pinned merged views.
  Not a default or a new persisted layout.
- [MA3616 frame emission](ma3616/README.md): plain visitor
  kept bytes exact but did not materially lower the observed
  heap. [MA3626](ma3626/README.md) measures substantial scratch reuse savings; apply and cutoff durability remain separate MA3634 experiments.

As with multipart, independent patches carry their own
producer stamp against the same baseline. Compose desired
source changes and reattest once, don't stack stamps blindly.

[MA3644 checkpointed PlanHistoryPrune projection](ma3644/README.md)
and its [exact patch](ma3644/sealed-df104-105-projected-prune-history-view.patch)
now pass the larger real archive, race and both builds.
See [MA3630](ma3630/README.md) for the real whole-plan
protected/dense tradeoff; single-key lookup is unchanged.
