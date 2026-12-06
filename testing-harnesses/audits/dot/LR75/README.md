# LR75 complete: forward read placement helps, but direction alone does not transfer

**LR75_PARTIAL.** Keep MA123 unchanged. Three physically tested patches and six full research sources are retained. The most useful result is a held-out counterexample: recent direction is insufficient to choose a pack window.

| Lane | Signed bytes / calls | First pack corpus bytes / calls | Held-out pack corpus bytes / calls |
|---|---:|---:|---:|
| Forward 128 KiB | 0.513× / 0.607× | 0.749× / 0.802× | 0.947× / 1.024× |
| Page-rounded forward | 0.520× / 0.607× | 0.751× / 0.802× | 0.958× / 1.030× |
| Causal 64 KiB anchor with backward bias | 0.659× / 0.720× | 0.731× / 0.776× | 0.961× / 1.009× |

Stock MA123 used 636 / 1,573 / 658 reads and 75,036,324 / 211,827,107 / 84,623,356 bytes respectively. Ratios are pooled totals, not averages of the cohort ratios. Every candidate preserved the 1 MiB retained backing budget and old file/record formats. The experiment measures bytes returned by pack loads and successful file-read operations, not kernel pages, SSD traffic, signed request latency or real remote costs.

- The simple forward geometry cut signed p95 from 5 to 3 calls and about 603–610 kB to 308–312 kB per run, but regressed the main pack reverse cohorts by 56–58% bytes and 69–73% calls. Page rounding did not fix direction.
- The causal rule almost erased that main-corpus counterexample, but held-out native reverse was **1.482× bytes and 1.396× calls**. Held-out native stride and two-burst traces rose too. These are decisive no-default results even though pooled bytes still fell.
- Fixed 256 KiB (replay only) traded 39.8% fewer main pack calls for 13.9% more bytes; held-out calls dropped 45.3% at 3.5% fewer bytes. Smaller aligned windows traded bytes for operations; no universal winner. SIEVE/LRU did not change signed or held-out counters and were slightly worse in the main pack corpus.
- Weak hindsight with the next three demands available was a diagnostic only. It approached 0.279× signed bytes but 0.628× bytes at 1.565× calls on held-out packs. It is not a lower bound or an achievable scheduling policy.

**Qualification.** For each geometry, 216 signed HTTP ranges were checked byte-for-byte, plus 2,736 main and 2,736 held-out decode spans. Cumulative native operation and fetched-byte counts matched serial replay on all 13,086 get prefixes across 504 contexts per geometry. No serial trace exclusion or mismatch. Signed test runs were independent captures of the same fixture and strategy, not independent workload families. Programmed corpus range order probes behavior; pack contents are independently sourced. The causal prototype was never considered for promotion after holdout and is not race-qualified for release.

**Next.** Instead of treating offsets as a workload predictor, remove copies or combine reads using record metadata already known by the caller. Measure the cold cost of metadata and payload separately, then test authenticated byte-equivalence, EOF, raw alias ownership and fallback. An I/O-placement change should wait for actual record intent or a longer server trace with independent held-out working sets and matched page-cache state.

[Full sources and implications](LITERATURE.md) · [Reproduce](REPRODUCE.md) · [Raw replay](raw/replay.tsv)
