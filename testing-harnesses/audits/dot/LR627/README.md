# LR627: Physical bundle savings on copy-heavy snapshots

Write and sync the original archive and both independently
reconstructed variants on the same ext4 filesystem. Reconstruct
both variants from their actual file bytes and verify the exact
ordinary bundle end-to-end. Bounded frames touch only metadata;
a normal whole-file zlib stream is the compatibility baseline.

| Valid archive | Stock occupied MB | ~512 KiB metadata frames | Whole-file zlib-6 |
|---|---:|---:|---:|
| 730 copies of one root | 7.07 | 2.06 | 1.86 |
| 730 alternating copies of two roots | 7.62 | 2.68 | 2.47 |
| 640 tiny distinct objects | 0.479 | 0.459 | 0.348 |
| 48 wider distinct objects | 2.245 | 2.241 | 2.220 |

The copy cases saved ~65–71% using the bounded prototype and
~68–74% with the existing whole-file codec. The bounded option
limits the biggest realized metadata decode block to ~512 KiB
and leaves chunk payload bytes unchanged, but does not win on
total size. Prefer an ordinary wrapper for copy-heavy archival
exports if full decompression is acceptable. A new wire format
is not justified without an actual selective-access requirement.
