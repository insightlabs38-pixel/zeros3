# MA4480: one-pass Bloom gap dispatch under large metadata rosters
Standalone single-stamp candidate on pristine DF117/118. Preserve MA4472's existing frame members, exact eligibility, coverage, overfull and overlap behavior. With two or more eligible gaps, route each recorded interval once by binary search over the ordered gaps; retain the original single-gap scan.

| Eligible gaps (65,536-column geometry) | Scan every gap | Indexed dispatch |
|---|---:|---:|
| 32 | 2.57 ms | 0.097 ms |
| 256 | 15.51 ms | 0.207 ms |
| 1,024 | 118.44 ms | 0.761 ms |

Five rotated paired medians measure only boundary dispatch on constructed geometry. The zero/single-gap, randomized, overlap, duplicate, cap and ineligible-gap controls passed. The two real MA4472 file witnesses retained all 160 exact signed ranges and the same component-byte counts normal and race. Both Linux builds and forward/inverse checks passed. MA4482 separately qualifies exact recipe parity on a real table transformed to three independent large physical gaps. No aggregate ingest, remote or default claim.
