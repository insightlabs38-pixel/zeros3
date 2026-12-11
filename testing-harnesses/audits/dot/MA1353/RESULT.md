# MA1353: a held LIST descriptor helps locality, not the general path

Compared DF71/72 verified manifest-time reads against keeping
one successful pack descriptor between rows. The default closes
each borrowed reference; both arms retain normal digest checks.
All 28 paired 1,000-row readings returned the same ordered times.

Clustered manifests across two packs: 1.04 → 0.92 ms median,
5/7 timing pairs faster. Interleaved manifests across 12 packs:
0.94 → 1.00 ms, 3/7 faster. The descriptor cache still opened
exactly two or 12 files in both arms, and allocation was
effectively unchanged. Keeping a descriptor isn't a general
improvement. Preserve the evidence while testing pack-ordered
reads separately, including a constrained descriptor-cache case.
No reader or cache policy changed.
