# MA2674: choose sparse projection banks from actual occupancy

MA2671 found a 4,096-path crossover where the row-count guess built
sparse banks, then promoted inside the same cold build. The authentic
CMake sample had 3,974 distinct leaves and 2,600 occupied sibling banks,
above the 60% bank threshold despite its leaf count being below 4,096.
An exact 512-byte occupancy bitmap now chooses the wide levels before
writing digests. Later edit-triggered promotion is unchanged.

Cold CMake warm-machine measurements (five-run allocated medians):
- 12 paths: 2.24 MB stock → 29 KB, unchanged from banked.
- 2,048 paths: 3.60 MB stock → 2.41 MB; occupancy keeps sparse rather
  than falling back to dense as in the conservative tiny-only control.
- 4,096 paths: old banked 6.36 MB → 4.96 MB, matching dense stock
  within 80 bytes rather than allocating both representations.
- 8,192 paths: occupancy and dense are within 0.2% of each other.

Full dispatcher requests encode the same root, 4/32-byte branches
and hints. Warm mix medians remain up to 13% above dense in isolated
lanes, despite identical allocated bytes, so this is a credible cold
layout improvement, not a universal speed claim. MA2677 isolates reply
construction separately. No default or protocol format change selected.

Base DF89/DF90 engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
The standalone candidate includes MA2666's bank layout and the new
selection; do not stack it over the older experimental patch.

The exact branch/hint and signed replication controls passed normally
and under the race detector (two groups each). The external old-peer
binary case was skipped. Pre-stamp candidate: `fd0d17e64d1681424d601fdd1b4745a0b2b22736`.
