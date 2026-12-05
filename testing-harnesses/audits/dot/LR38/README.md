# LR38: Fixed-budget matcher reuse and exact compact index slots

**Verdict: PROMISING for one memory-sensitive lane; no default change recommended.** Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. [Seven full PDFs and one complete backup-storage article](SOURCES.md) informed fixed-order cache replay, scheduling, and exact physical slot experiments.

## Fixed-order cache policies did not help

I reconstructed actual eviction and opcode-index build behavior from 20 native captures across five dataset/discovery lanes and two worker counts. At 48 MiB, serial LRU replay matched every lookup and victim. None of the nine alternate policies reduced weighted rebuild cost in any of the ten serial runs. Even with future knowledge and fractional residency, modeled headroom was only **4.6–9.4% of rebuild cost** at the observed demand order. The one-/four-worker traces distinguished native hits from joins and did not observe delayed joins on these workloads. Results do not preclude a different execution order.

## A smaller verification window reversed on the holdout

On the five-version panel, all six sizes made the same 864 builds because that panel did not enter base-major index construction. A nine-version positive control did. Three alternating pairs compare 64 MiB → 1 MiB target windows; candidate hashes, encodes, verified counts and work matched.

| Cohort | Index builds | Allocated during generation | Paired elapsed ratio |
| --- | ---: | ---: | ---: |
| dense-9 | 431 → 216 | 2,592.2 → 2,138.1 MB | 1.05× |
| hetero-9 | 431 → 595 | 6,967.7 → 9,299.8 MB | 1.02× |

The smaller batch trades off inter-phase reuse against coalescing bases within one verification window; no universal cap follows. The generated dense panel saved allocations but did not establish a wall-time win. Keep the stock window and [retain the tested ablation](patches/warm-window.patch).

## Exact six-byte slots cut allocation, but are not a general speedup

Both layouts keep every 24-bit anchor tag and exact offset, preserving every slot and match program. Interleaved publication also passed the native record oracle. They pack only a single source below 16 MiB, falling back to the original dense table otherwise. No persisted layout or validation changes.

| Native fixture | Allocated, stock → interleaved | Paired elapsed ratio and range | Process peak RSS |
| --- | ---: | ---: | ---: |
| text-wide | 3,906.7 → 3,553.0 MB | 1.12× (1.00×–1.21×) | 248 → 256 MiB |
| binary-wide | 4,353.5 → 3,952.9 MB | 1.05× (1.03×–1.24×) | 268 → 277 MiB |
| ladder-wide | 5,162.7 → 4,705.6 MB | 1.03× (0.99×–1.04×) | 305 → 307 MiB |
| group-true | 395.9 → 272.4 MB | 0.89× (0.82×–1.39×) | 235 → 184 MiB |

The grouped fixture uses previously acquired release data; it had 69 encodes, unlike the wider generated panels. Packed bytes did not improve projected retained-cache rebuild counts on the measured streams. The split layout did not solve the time tradeoff. The separate low-tag-first probe passed exactness; two follow-up pairs were slower than both stock and the original interleaved layout (vs stock: 1.22×, 1.26×, 1.29× for text, binary and grouped cases). See [raw timings](raw/probe-pairs.tsv), not a universal CPU or memory claim.

The [interleaved patch](patches/interleaved.patch) passed exact slot/match, shared-flight and eviction controls, normal and race suites, vet and standalone compilation. The default engine, eviction rule and verification window stay unchanged on other branches. See [method](METHOD.md), [reproduction](REPRODUCE.md) and [MA60 handoff](NEXT.md).
