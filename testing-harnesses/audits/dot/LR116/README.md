# LR116: cold snapshot page publication, mixed reuse and recovery
The LR115 straight-line ext4 gain repeated across page-change shapes. Every candidate still writes a durable temp file per new page, renames it, and waits for all work before the existing page-directory sync. Only then can a snapshot index be written. Existing pages are still compared byte for byte. Allocation placement and page format are unchanged.

| 8,192-row fixture | Median new pages | Serial ext4 ms | Fixed 4 ext4 ms | Adaptive ext4 ms |
|---|---:|---:|---:|---:|
| Same | 0 | 13.26 | 11.41 | 11.72 |
| One changed row | 3 | 11.41 | 10.44 | 11.54 |
| Localized edits | 11 | 18.67 | 13.10 | 15.07 |
| Dispersed edits | 63 | 63.53 | 40.02 | 35.58 |
| Cold | 136 | 114.48 | 57.40 | 62.92 |

These P4 medians each combine ten rotated samples. Width 8 did not reliably beat width 4. On tmpfs, 8,192-row cold took 9.59 ms serial, 12.04 ms fixed 4, and 10.01 ms adaptive. The adaptive probe serializes the first three new writes and only widens if each took at least 250 μs. Its separately recorded P2 decisions stayed serial on every active tmpfs cell and widened on every ext4 8,192-row cold/dispersed repetition; all-warm had no new writes to time.

Four writer threads in the ext4 test independently reconstructed fully readable indexes. Same-content simultaneous publishers took a median 111 → 94 ms (serial → adaptive); disjoint publishers took 157 → 132 ms. Four repetitions and a virtual disk aren't enough to select an unconstrained default. Same-root contenders can duplicate some new-page writes before another one becomes visible. A native candidate should cap extra parallel batches across requests and keep ordinary serial paths available.

Nine ext4 process-kill/reopen cases passed: old index readable every time, new absent before and after the page-directory sync but before publishing its index, and new readable after its index sync. No power interruption, host loss, or controller-cache behavior was exercised.

**Verdict:** carry an independently testable bounded native candidate into MA179. Don't infer ext4 internals from timings, skip any sync, or promise a universal latency gain.

The contending-writer and all three process-death guards also passed under the race detector on ext4. Racing runs are correctness receipts, not timing claims.
