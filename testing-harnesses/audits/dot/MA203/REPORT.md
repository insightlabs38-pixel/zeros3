# MA203 complete: direct single-GET fill on owned contiguous pages

Borrow each consecutive owned page-pointer view instead of allocating a
second list. If the entire fill needs one ranged GET, run it directly with
no goroutine or WaitGroup. Otherwise use the existing concurrent dispatch
for all runs; an inline-last variant could reorder demand so it remains a
comparison only. Keep Range and response validation, payload buffer
ownership, failure and partial-fill settlement, and cache format.

Four initial variants separated pointer-list allocation from dispatch,
then a guarded version kept multi-request dispatch unchanged. Exact MA202
rebased binaries calibrated with a byte-identical A/A alias. For a 16 KiB
page plus a 129 B tail, immediate native transport measured
**35.79/33.60→22.03 µs** and about **3 fewer allocations per fill**, keeping
one GET and exact bytes. The 16-page cell showed no repeatable latency gain.
Fragmented twelve-GET 2 ms transport measured 4.99/5.14→4.96 ms; large
two-GET control was 7.30/7.07→7.42 ms amid substantial order variance.
Do not infer a remote-latency improvement from the small immediate case.

A stepped native transport withheld the second page while a concurrent
reader received exact first-page bytes. Both variants issued one GET,
and the reservation drained after the second page arrived. Native
DF22 offload/read/recall/collect and DF23 native, raw/blocked spans plus
disk-cache restart passed under race with the new stepped test
(39.295 s). Standalone build, vet and exact reapplication passed.

Selected source SHA-256: `f8955b492fbe4d7307f752c71b1248751080064a5dfbd9e0d3c3ce89295ce0a7`.
