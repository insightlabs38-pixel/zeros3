# LR114: exact paged catalog fragments with fresh proof reads

**Leaf serialization is useful across changing roots.** Test
root-row reuse, cached whole-root canonical entries, decoded pages
only, and bounded per-leaf canonical JSON. Every page is read and
SHA-256 checked on each required visit, including on cache hits.
Each descriptor also recomputes its exact native portable SHA/CRC.
No I/O reduction or weakening of proof is claimed.

| Native paged catalog | Original | Leaf fragments |
|---|---:|---:|
| Same root, P2 | 61.98 ms / 55.65 MB | 17.94 ms / 7.12 MB |
| Alternating roots, P2 | 70.62 ms / 55.37 MB | 17.47 ms / 7.00 MB |
| Drifting roots, P2 | 69.87 ms / 55.44 MB | 22.66 ms / 7.22 MB |
| Drifting roots, P4 | 61.66 ms / 57.69 MB | 20.77 ms / 8.35 MB |
| Full change, no sharing, P2 | 9.32 ms / 9.30 MB | 9.39 ms / 6.18 MB |

Five paired rotations. The first three shapes use 32 snapshots
of 1,024 rows; full change uses 16 of 384 rows. In P4 drift the
leaf method still issues 512 page requests and hits 434 decoded
cache entries. Paid memory for those temporary parsed pages and
fragments was estimated at 1.22 MB. Whole-root canonical reuse is
faster on identical roots but slower than original on drift; parsed
leaf reuse alone does not avoid enough serialization cost.

Every summary matched. Re-reading a damaged or missing page after
cache population still failed, as did an intact tree coupled to a
different portable digest. Prototype has no effect on default writer,
signed routes or maintenance; MA177 will qualify the leaf mode
on actual signed catalog output.
