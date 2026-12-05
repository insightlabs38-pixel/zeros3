# MA36: remove per-row heap churn from verified locator scans

**Verdict: keep cursor-owned scratch plus run-length-capped buffering.** The code keeps the original ReadFull, decoder, checksum, binding, grouping and fallback behavior. It changes no format or candidate-selection logic. Both parts are separately reusable. The buffered-view alternative was exact and often faster in the kernel, but the selected patch keeps the smaller semantic change.

### True persisted-run scan, exact output in both paths

Medians over six rotated repeats. Elapsed work is the checked native stream and output fold, not the whole maintenance pass or a user GET. “Heap B” is cumulative bytes allocated per stream (not peak RSS).

| Fixture | Physical rows / runs | Heap B stock → selected | Allocations stock → selected | Median paired CPU change |
| --- | ---: | ---: | ---: | ---: |
| Large bridge | 144,302 / 1 | 9,498,640 → 263,296 | 144,311 → 8 | −27.2% |
| Small bridge | 18,022 / 4 | 2,204,352 → 592,128 | 18,050 → 24 | −16.4% |
| Tiny bridge | 2,243 / 2 | 669,024 → 132,224 | 2,257 → 12 | −15.0% |
| GNU coreutils 9.11 | 6,408 / 2 | 935,264 → 312,128 | 6,420 → 10 | −49.1% |
| Zstandard 1.5.7 | 2,376 / 4 | 1,202,368 → 150,144 | 2,400 → 20 | −56.0% |
| Libarchive 3.8.9 | 8,904 / 5 | 1,882,736 → 460,832 | 8,934 → 25 | −35.8% |

- The large bridge isolates reusable row scratch: capping alone did not change its allocation. The tiny bridge shows the cost of the fixed buffer: capping alone cut 669,024 → 275,808 B, but still allocated for each row. The combination addresses both.
- Buffered Peek avoided the per-row copy and was faster in large/mid-sized bridge lanes. It borrows bytes from bufio, so its lifetime and normal short-I/O behavior matter. Kept as an independent comparison patch, not the main recommendation.
- Six alternating architecture/field comparators plus the actual selected engine matched decoded records, grouping, row count, and physical precedence on persisted files. Four concurrent cursors shared no row scratch. Tested ordinary short I/O at every partial length from 0 through 56.
- All three native holdouts used real archive fragments, ordinary segment append, delete/prune, an old snapshot-only object and bounded online maintenance. Deep verification, 444 signed full/range responses, three expired 404 responses, and three snapshot-only byte comparisons passed after reopen. Standalone and focused suites are in the receipts.

Six affected cases, four focused race cases and a single-file standalone build passed. Applying the prior LR25 patch alongside the selected patch also passed three composition smoke tests. See [qualification receipts](raw/qualification.txt).

Baseline DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. Later DF39 claim was read-only and the source was unchanged at the claim. No production branch was modified.

[Selected patch](patches/owned-capped.patch) · [Cursor scratch alone](patches/owned.patch) · [Buffer cap alone](patches/capped.patch) · [Buffered-view alternative](patches/peek-capped.patch) · [Audit](AUDIT.md) · [Reproduce](REPRODUCE.md)
