# LR171: word-level coverage unions for exact context proof

**PROMISING kernel result.** Context checks need the union of positions supported by exact words, not the number or order of source occurrences. Compare the native-style byte mask, an incremental bitmap with popcount of newly set positions, and an offline difference array. The candidate records support only after a witness has been established and models the same covered interval, never accepting from the rolling hash alone.

| 64 KiB exact coverage, already-proven hit offsets | Bitset / stock | Difference array / stock | Stock A/A |
|---|---:|---:|---:|
| Every adjacent start | .324× | .372× | .993× |
| Sparse starts every 27 positions | .795× | 6.195× | 1.928× |
| Repeated positions | .253× | .680× | .787× |
| Full aligned windows | .353× | 4.474× | 1.279× |

At this size, working-state bytes are 65,536 for byte mask, 8,192 for word bitmap and 278,528 for the separate difference-state/bitmap alternative. Directly measure each representation, compare exact sets only outside the timed loop, and retain 1,600 randomized exactness panels across nonaligned sizes and widths. Sparse timing is noisy. These ratios do not include native streaming word discovery, content proof acceptance, claim synchronization, or final boundary checks.

The interval method is attractive only as downstream proof storage with actual full-word verification and efficient discovery of uncovered regions. Difference array loses on sparse cases and forces a whole readout pass. Prototype kept without changing runtime. [Sources](SOURCES.md) · [Reproduction](REPRODUCE.md).
