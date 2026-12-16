# LR1062: eviction choice is not monotonic on the IBM range excerpt
Read [IBM’s object-level FIFO/LRU study](https://research.ibm.com/publications/its-time-to-revisit-lru-vs-fifo)
and [SIEVE's queue/hand algorithm](https://www.usenix.org/conference/nsdi24/presentation/zhang-yazhuo).
Replayed the LR1060 pinned excerpt at equal byte budgets and admission,
with FIFO, LRU and a byte-bounded SIEVE arm. Cross-checked six SIEVE
results with an independent array/cursor implementation plus a toy
oldest-page-visited retaining test. Hosted JavaScript; no native rerun.
- 64 KiB pages, 16 MiB, bounded admission, no speculation: FIFO 2.976 GB,
  LRU 2.986 GB, SIEVE 3.971 GB. At 4 MiB the same ordering of policies
  reverses weakly: 4.023 GB, 4.022 GB and 4.021 GB respectively.
- Lower SIEVE visited-bit changes did not compensate for dramatically
  larger modeled byte demand at 16 MiB. Its queue mechanism was applied
  to size-bounded *pages*, not the papers' original object workloads.
  No cache CPU/lock timings, clocks, real cache execution or policy change.
- At 16 MiB, FIFO's ~0.33% byte advantage over LRU is too small to turn
  into an engine default from one selected excerpt. Worth re-evaluating
  only with larger independent traces and resident metadata profiles.
- Reproduce: node lr1062/replay.js /path/to/pinned/IBMObjectStoreSample
  (same file and checksum as LR1060; no raw sample redistributed).
