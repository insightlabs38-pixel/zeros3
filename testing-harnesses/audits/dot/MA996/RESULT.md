# MA996: three executable normalization mechanisms after split writes

Each of 60 real stock executable builds produced the same canonical digest, representation ID/size, and byte-exact native whole restoration as its baseline. The restart oracle matched 603 ordinary geometries, including a dense chain crossing boundaries and disjoint/equal endpoints. Baseline already includes MA992 split writes. Five rotated pairs; the A/A CPU pair range is wide, so allocation is the claim.

| Arm | ELF allocated bytes | PE allocated bytes | ELF paired CPU ratio | PE paired CPU ratio |
| --- | ---: | ---: | ---: | ---: |
| Incumbent, median | 32.77 MB | 30.02 MB | 1.00 | 1.00 |
| Delay last code write, no clone | 29.43 MB | 27.60 MB | 1.095 | 0.933 |
| Incremental restart offsets, no span list | 27.20 MB | 25.66 MB | 0.905 | 0.955 |
| Pointer marker before map | 32.77 MB | 30.02 MB | 1.129 | 0.872 |
| Combined | 23.88 MB | 23.23 MB | 0.930 | 0.833 |

Only incremental restart construction advances to clean qualification (MA998). It gives reproducible 14.5–17.0% allocation reductions on both fixtures with the same actual root. Delayed code writes save scratch but ELF CPU was worse; the pointer marker ordering was mixed. Carry both as optional experiments, not a combined recommendation.

The independent oracle keeps a cursor across block boundaries. For any connected union of strictly overlapping movement intervals, stock advances the first strictly contained boundary to the union endpoint and does not revisit consumed spans for later boundaries. This includes the original clipping rule. No persistent format changes.
