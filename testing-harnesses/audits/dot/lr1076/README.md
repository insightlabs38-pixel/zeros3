# LR1076: exact Pareto segmentation on actual Bloom boundaries
Real MA4468 filter intervals, two contiguous gaps 299,657/524,944 bytes.
Optimize member demand for independently cold full-filter/header/mixed
queries across a bounded set of actual starts, ends and +64 positions.
This is an oracle on known access shapes, excluding recipe bytes, cache,
CPU and backend effects. A fixed 32 KiB grid loses to filtering-aligned
members under these observed cold demands. At 16 boundaries, the
optimal mixed gap-only totals are 1.23/2.47 MB vs uncut 23.97/42.00 MB.
Thirty-two pieces can beat 40 aligned on the mixed objective by putting
cuts inside large filters (primarily for headers); no recommendation to
fragment them that way without distribution and whole-read evidence.
