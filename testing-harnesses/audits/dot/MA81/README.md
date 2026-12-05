# MA81: Exact Brotli encoder workspace and output failures

Pin: closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, contiguous 116245–118533. The only later-line glue is in candidate search/probe preparation. No archive grammar change.

| Finding | Result |
|---|---|
| Output failures did not stop in-flight encoding | On a real 3,065,627-byte TypeScript input, a sink rejecting its first write made stock process the entire input; a sink returning a short count and nil error got 12 partial writes and reported success. The selected patch rejects either after the first write at 262,144 input bytes. A later Finish continues to return the same error. |
| Workspace capacity tracks preset quality, not the few occupied rows | Grow-only reuse cut jQuery q7 allocations from 70.65 to 52.50 MB but regressed a warm 8 KiB hit. All-sparse trial cut hard q7 to 6.58 MB but still imposed new work on cheap hits. Select dense first, and switch to a local sparse workspace after a failed probe only for decoded bodies in the 16–64 KiB interval. With LR48 pruning on both sides, q7 32 KiB hit allocated 70.65 → 9.73 MB, q11 miss 70.74 → 14.48 MB, and CommonMark q9 51.23 → 7.91 MB. |
| Parallel pressure is a separate decision | Four concurrent callers, 12 verified q7 requests, measured 932 → 129 MB total allocation and peak RSS 223,836 → 119,940 KiB in isolated processes. The more aggressive sparse trial used 31,192 KiB but failed the cheap-hit economics. The guarded retry leaves 8 KiB allocation in the same range and does not change the ≥64 KiB hash-table path. |
| Trace partition and bit/entropy scratch | Prepare immutable stored-block marks once, lazy-allocate the map, and reset private probe cursors per attempt. Retain as part of the selected bounded search. Word-sized bit writes and stack scratch for single-history entropy tables recovered identical bytes but had mixed measurements: retained as standalone alternatives, not selected. |

### Exactness and negatives

Stock and selected matched 194 ordered receipts: first exact recipe or miss on 132 independent producer streams, and 62 direct one-shot/streamed output digests including explicit flush boundaries. The row oracle covered 4,991,563 cells under high collisions, quality changes and counter wrap. The selected candidate passed three race checks and the four native pinned producer tests. Two real PyArrow Brotli objects still used native archives and all eight signed whole/range reads matched after GC, repack, compact and reopen. Standalone build and vet passed.

Timings vary on this shared cloud host. Do not generalize a single run's wide or cheap-case latency; the reproducible evidence is candidate selection, bounded work and allocation. These are bytes allocated or process RSS, not smaller stored object bytes. See PATCHES.md for using this with existing LR48 and MA80 patches.

The 4/8/16-slot sweep passed collision parity. Four slots repeatedly increased spill work. Sixteen lowered allocated bytes on these three harder inputs, but timing and retained row size tradeoffs varied; it stays a reproducible alternate until independently held-out input mixtures justify replacing the tested eight-slot configuration.
