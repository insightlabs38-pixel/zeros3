# LR37: Exact compression of the optimizer R cache

**Verdict: NEGATIVE_WITH_EVIDENCE for a general format replacement.** The frozen decimal-scale-plus-fallback rule passed only one of three wider native holdouts. A smaller same-format reader patch is independent. Work is pinned to closed DF39 and compares the already verified MA56 writer/loader.

## Whole-file results
Six complete papers plus a current full publisher article motivated the tests. See [sources and section-level mapping](SOURCES.md), the [frozen gate](FROZEN.md), and [exact reproduction](REPRODUCE.md). Eleven genuine optimizer R files cover original DF24, edited text, JSON, binary, high-entropy edits, and varying lengths. Complete captured files are included.

| Wider native holdout | Stock → frozen gated file | Allocated ext4 bytes | Outcome |
| --- | ---: | ---: | --- |
| Structured binary, 560 rows | 10,810 → 10,810 | 12,288 → 12,288 | Exact stock fallback |
| Localized high-entropy edits, 600 rows | 12,069 → 12,069 | 12,288 → 12,288 | Exact stock fallback |
| Variable size ladder, 640 rows | 20,412 → 16,178 | 20,480 → 16,384 | One block saved; file decoder 236 → 48 µs |

The two fallback workloads paid for a second compression attempt: approximately 2.30× and 1.39× paired encode time. The positive ladder lane still took around 1.39× encode time. The gates protected file size, not CPU. Stronger generic DEFLATE and exact dictionaries did not reclaim a block on the other holdouts. The dictionary reduced the entropy file to 10,868 logical bytes but remained in its existing allocation.

The two losing workloads had only 39 and 75 distinct modeled cost pairs. Standard DEFLATE already captures much of that repetition; cryptographic keys alone occupy 8,960 and 9,600 bytes before generic compression. Raw prefix tokens grew all 11 genuine captures. On one 131,072-row synthetic control, merely ordering identical data by SHA changed the XOR frame from 2.31 to 3.61 MB. Checked block scaling was less order-sensitive (2.13 → 2.65 MB), but control wins are not a substitute for missing holdout breadth.

## Tested native artifacts
- [Exact codec experiment](patches/df39-scale.patch): normal source compiler, physical R output and unchanged reopened plans/hit counts on text, binary and varying-size fixtures. The two encoded histories also reopened the legacy payload. Four synthetic native envelopes preserve every source bit, and the same writer leaves non-R cache kinds untouched. **Not recommended as a default.**
- [Independent same-format loader patch](patches/df39-prealloc.patch): reserve the map from the validated row count, without modifying any stored bytes. Five native file-reader pairs reduced median time at 131,072 rows from 64.94 to 48.69 ms and allocated bytes from 43.08 to 30.49 MB per load. Smaller controls improved too: 8,192 rows used 2.75 → 1.97 MB and 3.08 → 2.75 ms. These are isolated production-loader calls on generated tables, not end-to-end optimizer speedups.
- The direct parser comparison independently held the same format and improved the three native held-out replay allocations. The experimental layout and the map reservation also have [incremental MA56 patches](patches/). Both variants compile as a standalone Go file; the same-format patch has focused affected/race receipts. See [next investigation](NEXT.md).

The existing small-filesystem disk-pressure test was skipped because no test mount was configured. The cache-authority, eviction, corruption, and legacy reader tests ran without needing that prerequisite.
