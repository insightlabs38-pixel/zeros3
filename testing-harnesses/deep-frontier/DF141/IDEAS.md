# DF141 ideas beyond the mission

- Online repair: a server could swap a damaged pack from its set under the maintenance lock, as an online pass swaps a rewritten one. It needs
  the reader-lease rules of pack retirement; today `repair` is offline like `scrub` repair.
- Protect the metadata: seal journal segments and snapshots as packs do, then the same sets cover them. The formats must first have an immutable, named unit.
- Small packs dominate the overhead (39-65%). One set over several small packs of one birth cohort would approach 2/16, but retirement of one member
  then forces a re-encode; F37's cost figures for cross-pack groups say to measure lifetimes first.
