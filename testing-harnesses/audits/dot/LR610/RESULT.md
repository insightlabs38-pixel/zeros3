# LR610: Adjacent descents alone miss some physically striped input

[Virtual-Memory Powersort (ESA 2026)](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.ESA.2026.14)
distinguishes natural runs from comparison and data-movement cost.
[SuccinctSortedArray (Dec. 2026 preprint)](https://arxiv.org/pdf/2612.15739)
uses variable-width buckets for a dynamic persistent array; ZeroS3's
pending order is a transient index, not a reason to change its format.
The evaluated transfer is a smaller question: cheap presortedness
and pack-locality signals to choose an existing exact ordering method.

At 65,536 distinct positions, an adjacent swap and rotated halves
both have one descent but respectively 1 and 1,073,741,824 inversions.
A 64-way striped order has only 1,023 adjacent descents, below a
one-in-eight cutoff, despite 65,535 pack transitions. In contrast,
shuffled complete pack runs can have many inversions but just 63
pack transitions and are not scored as striped. An already ordered
sequence should not sort even when it crosses pack boundaries.

The attached model verifies these distinctions with exact inversion
counts. It motivates measuring both descents and pack transitions in
the native MA1876 trial, not hard-coding a general adaptive sort or
promising time proportional to those metrics. No format or verification
change. Reproduce: `python3 model.py >geometry.csv`.
