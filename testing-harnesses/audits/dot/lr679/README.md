# LR679: keep more anchors when coalescing explicit tiny seals

Start with 32 actual explicitly small J1 seals. Copy the existing
compressed blocks within groups of 2, 4, 8, or all 32 into ordinary
segments on offline scratch clones. Exact logical journal bytes,
deep verify, reopened survivors and all five older cursor anchors
match. Neither compressed blocks nor the file format are changed.

| Segments per group | Remaining files | Allocated history + descriptor |
|---:|---:|---:|
| 1 (stock) | 32 | 135,168 B |
| 2 | 16 | 69,632 B |
| 4 | 8 | 69,632 B |
| 8 | 4 | 69,632 B |
| 32 | 1 | 69,632 B |

Pairing saved 48.5% physical history allocation, exactly as much
as merging everything in this fixture. Across five older anchors,
paired median wall-time ratios for pairs were .91–1.07
with mixed wins; for all 32 they were 1.19–1.90. Cursor allocation
was effectively unchanged with pairs, versus 7.4–14.4% higher with
one segment. Seven alternating groups of seven checks per anchor.

On this manual small-seal fixture, pairwise offline coalescing
is a better storage/anchor compromise than full coalescing. Do
not retrofit it onto ordinary seal activity: LR678's normal-floor
cohort saved zero physical bytes and full coalescing slowed cursors.
