# MA150 first screen

Pin MA149-selected source a9fccd8339de8f450b4db9b3030016fb419d2888a604ceb97e1c0d64adb9dc15. Read-side LR90 projection is independent and not replayed.
Compare four changes against an identical copy of the actual builder in
the same binary: reuse its private immediate-copy scratch; use MA148's
exact validation-only geometry reader; count eligible directory rows and
append bytes directly to the final wire; combine all three.

No alternative may change complete body identity, per-raw-record digests,
restart-table confirmation, dictionary citation, byte layout, fallback, read
count/order, or publication. Use true sealed raw, blocked, mixed, large and
short-only pack fixtures (benchmark) and LZRC with a cited dictionary
(parity); compare expected stub alignment at three offsets and readAt
calls/bytes, and reject an incorrect pack ID on every arm.
Bench memory-resident pack bytes to isolate constructor time and allocation;
follow with selected real offload/stub tests. Retain negative ablations.
