# MA1034: exact region shortlisting and coverage

Integrated DF65/66 097a411. Independent modes: bounded top-K heap; invert coverage traversal on short posting lists; shared coverage rows; fast empty/single-posting lookup. Real archive sections and two engineered posting distributions, with duplicates, common features, cutoff ties, discounts and candidates from the same key. Three repeats.

- 630 direct equivalence cases (90 configurations × seven modes) matched full order, coverage scores and bits. Extra posting lookups cover missing, singleton, repeated and full hit cases.
- The inverted membership traversal is the strongest signal: real release ranks took 0.40× at v0 and 0.74× at v2 relative to first stock, with A/A 0.87× and 1.05×. Rare synthetic wide v0 fell to 0.64×. Common-heavy small v2 rose to 1.14×, so do not replace all traversals.
- Bounded top-K held scores/rank exact and saved 38% allocated bytes in medium-wide and common-wide fixtures, with little small/real memory effect alone. Fast posting exits alone did not earn inclusion.
- The wide rare stack was 0.42× with 38% lower allocation in one shape, but forcing the same stack on small common-heavy data regressed up to 1.55×. Do not select the unconditional stack or default shared retention of cold rows.
- Next: choose a structural gate from posting work avoided, only use heap past material size, then verify unchanged native region optimizer plans and bytes on independent tar history.
