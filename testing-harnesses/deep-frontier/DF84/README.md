# DF84 · Bounded reuse for large-object (windowed) delta optimization

**Baseline:** research/next 0796cc9ed. Host: 4 vCPU, 16 GiB, Go 1.27.0, no PMU. Lab: code/zeros3_df84lab_test.go.txt (tag `df84lab`) on real version histories: kubectl (kub), CPython tar (py), Go tar (go), plus held-out Terraform, Node and PostgreSQL tar (c-tf, c-node, c-pg). Also a generated 48 MiB block-image stress family (blk48) and a high-entropy control (gotgz). Raw data: raw/sweep.tsv, raw/ab.tsv, raw/life.tsv, raw/prof.txt.

## Cost map (raw/prof.txt; pprof labels on kub/blk48/py)
- Each windowed pair decoded its target and base again and built a fresh base index (a 128 MiB table for a 49 MiB base). Apply repeated the decode, the index and the encode for each chosen option. Each target's frame SHA-256s were recomputed for every (base, locality) encode.
- Windowed CPU on kub: encode 54 s, index 12.7 s, price 4.8 s, source 0.6 s. On blk48: index 24.8 s, encode 12.5 s.
- A base above 128 MiB was streamed: each page miss re-read and re-verified a CDC chunk. On go (252 MiB) that was 280 GB read per pass, 598 CPU-s, 33% of it SHA-256.

## Change (zeros3.go: rgWinPool, rgGraph.source/windex/winEncode, windowedOpts, encodeFor)
1. **Pass-scoped windowed pool** with a byte budget: `rgWinBudget` is 384 MiB, cut to a quarter of the process memory limit if one is set. It holds decoded contents, anchor indexes and the envelopes discovery already encoded.
   - An entry is charged from admission, whether borrowed, building or retained.
   - Concurrent misses share one build, built outside the lock. A failed build is dropped and never served.
   - Only unborrowed entries are evicted: indexes first, then contents, then envelopes, oldest release first within each kind.
   - A pair's target, base and index are always admitted, so an oversize pair cannot deadlock. Pairs run one at a time, so that floor is the only overrun.
   - The pool dies with its graph and returns its memory then. It is not a durable cache. Keys are content SHA-256 and size.
2. **Apply reuses the planned envelope** only when its SHA-256 equals the option's sum. Publication still requires `authProveContext`, an independent decode. Otherwise apply re-encodes as before.
3. **Per-target frame-digest memo** (`dwDcoreWParams.Sums`). In-memory sources are read in place by the index build, page views and target windows (`dwDcore_mem`).
4. **`rgMemSource` raised from 128 MiB to `xdMaxObject` (256 MiB).** A budget-gated decode made go flip between 283 and 691 CPU-s.
5. The report gains `windowed` (`WindowedStats`). Producer identities O/P were regenerated, so cached option entries of those kinds miss once. The pool waits on builds, not on the context: that keeps the DF45 closure free of unreviewed escapes.

## Results: interleaved fresh processes, medians (base 2 runs, candidate 3). Authority digests identical; readback exact; deep verify OK everywhere.
| family | CPU-s | wall s | peak RSS MiB | read GB | warm re-opt CPU-s |
|---|---|---|---|---|---|
| kub (49 MiB ×6) | 88.1 → 68.3 (−23%) | 56.4 → 45.9 | 1296 → 1477 (+14%) | 2.01 → 1.14 | 4.8 → 5.4 |
| py (99 MiB ×5) | 50.3 → 35.2 (−30%) | 32.4 → 25.0 | 1084 → 1148 (+6%) | 8.47 → 7.15 | 0.5 → 0.6 |
| blk48 (stress) | 42.2 → 24.2 (−43%) | 27.1 → 17.9 | 717 → 801 (+12%) | 3.15 → 1.65 | 0.1 → 0.1 |
| c-tf (85 MiB ×6, held out) | 184.0 → 146.1 (−21%) | 117.0 → 98.0 | 2158 → 2326 (+8%) | 3.48 → 2.23 | 11.5 → 12.4 |
| c-node (107 MiB ×5, held out) | 147.0 → 121.3 (−17%) | 95.4 → 82.9 | 1672 → 1812 (+8%) | 3.78 → 2.81 | 7.0 → 8.0 |
| c-pg (157 MiB ×4, held out) | 192.5 → 54.3 (−72%) | 94.5 → 40.7 | 816 → 1247 (+53%) | 141.5 → 9.9 | 7.6 → 7.3 |
| gotgz (control) | 32.8 → 31.5 | 17.6 → 17.3 | 821 → 1355 (+65%) | 1.16 → 1.16 | 0.1 → 0.1 |
| go (252 MiB ×4, 1 run) | 598 → 278 (−54%) | 351 → 219 | 2059 → 2855 (+39%) | 280 → 17.5 | – |
- Lifecycle on kub (raw/life.tsv): optimize, warm re-optimize, maintenance and prune match base in digests and bytes. Under a 1 GiB memory limit (budget 256 MiB): kub −15% CPU at equal RSS (1047 → 1043); py −15% CPU, RSS 1044 → 965.

## Budget frontier (raw/sweep.tsv; CPU-s / peak RSS MiB)
| family | base | 256 MiB | 384 MiB | 512 MiB | 1 GiB |
|---|---|---|---|---|---|
| kub | 96.8 / 1304 | 74.1 / 1392 | 70.2 / 1477 | 74.8 / 1749 | 65.5 / 2819 |
| blk48 | 45.5 / 715 | 26.4 / 584 | 26.1 / 796 | 24.0 / 988 | 18.9 / 1515 |
| py | 55.4 / 1088 | 44.3 / 963 | 39.8 / 1145 | 36.9 / 1364 | 32.0 / 2506 |

## Tradeoffs and limits
- Retained bytes are pointer-free but live, so GOGC doubles the heap goal over them. On the control, with nothing reused, peak RSS rises by about 2.5× the bytes retained beyond a pair's floor: 995 MiB at a 128 MiB budget, 1355 MiB at 384.
- Index reuse pays only near 1 GiB; the 384 MiB default gets its gains from contents, envelopes and digests. c-pg/go RSS comes from decoding both sides up to 256 MiB instead of streaming them (read GB −93%).
- A warm pass or readback right after a large one re-faults about 350k pages (≈ +0.9 CPU-s on kub), because the pool's memory goes back to the OS at pass end (RSS 1160 → 620 MiB then). Objects above 256 MiB that do not fit the budget still stream (unchanged path). Not built: see IDEAS.md.

## Qualification
- New `zeros3_df84_test.go` covers the pool: admission, eviction with borrowers, envelope admission, oversize, failed builds, and single-flight under concurrency. It also checks byte-identical records with no pool and streamed sources vs the default, small-budget and 1-worker runs, plus warm re-opt, the frame-digest memo, and refusal of a damaged retained envelope.
- 89 affected tests (DF84, DF30, DF42, B6, DF45, DF50, DF79, DF81, DF53/54, DF32/43, windowed authority/FB12/P8): native 84 pass, 5 env-gated skips. With `ZEROS3_G1_RETIRE_ALL=1`: 81 pass, 5 skip and 3 fail; the same 3 migrate tests fail identically on 0796cc9ed in that raw mode. `-race` on the pool tests passes. gofmt, vet and toc_check pass; DF45 producer table and DF50 source digest regenerated.
- **Integrated with DF85** (73786cc70; raw/integration.tsv, raw/validation.txt). The kub lifecycle (owgP + readback) vs 0796cc9ed: optimize 87.1 → 67.5 CPU-s, digests identical, exact readback, deep verify OK; maintenance within 0.2 CPU-s, final bytes equal (±6 B). DF85's 24 h small-store script: byte-hours 20.9e9 → 11.0e9 for +42% writes and get p50 11.5 → 17.5 µs (DF85's seal/merge tradeoff), verify OK. Combined regression: native 310 pass/60 skip; retired 307/60 plus the same 3. validate.sh fast and standard authority (both lanes) pass.
