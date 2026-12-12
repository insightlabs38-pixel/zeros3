# MA1892: Size-hinted root reads and an independently capped map reservation

Pinned DF79. Regular files 512 B through 1 MiB use the already-read size
as a capacity hint; the existing bound and full validation remain
authoritative. The second factor caps the parser's map reservation after
the descriptor-count bound has passed. No serialization change.

| Actual fixture | Root bytes | Root-loader cumulative allocations, stock / read / map / both |
|---|---:|---:|
| TAR, 1 member (1 descriptor) | 255 | 158 / 158 / 158 / 158 kB |
| TAR, 16 members | 2,858 | 932 / 701 / 869 / 639 kB |
| TAR, 64 members | 10,807 | 3,211 / 2,443 / 2,899 / 2,131 kB |
| Wide parser-only root | 315,113 | 28,877 / 22,262 / 25,441 / 18,826 kB |

Three rotated repeats; 60 loads per TAR arm, 18 parser-only loads per
wide arm. Complete native Verify reports, 108 signed ranges and canonical
root bytes matched. The largest row is metadata-only and not counted as
a real object replay. Results are for root loading, not whole Verify.
The raw CPU signal was mixed for individual arms; both reduced allocation
31–35% in the measured nontrivial roots. Exact clean qualification follows.
