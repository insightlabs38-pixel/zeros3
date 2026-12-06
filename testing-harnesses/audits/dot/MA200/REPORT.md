# MA200 complete: exact speculative remote-page reservations

Reserve only the missing pages that each prefetch is about to fetch. Count
and acquire under the same page lock, so a demand or a competing prefetch
cannot change ownership between those two operations. Release that exact
reservation after fills settle. A declined range no longer blocks smaller
later ranges; a range that needs no new owner starts no new task. The last
two decisions intentionally stop promoting all-ready no-op ranges in the
LRU. No change to object identity, range merging, payload checks, serialized
bytes or ordinary demand acquisition.

**Exact binaries:** 216 timed native-read cases with local shaped HTTP;
all six orders of base, candidate, and a byte-identical base alias, over
six mixes and two link profiles. In the fast warm-first mix, base/alias
82.99/85.14→12.51 ms and **21→11 GETs** without changing **360,448 B**
transferred. Slow warm-first 407.96/407.24→61.46 ms. Oversize-first
slow case fell from 1226.01/1227.66→1063.09 ms with 36 GETs and identical
bytes. Sparse, dense real packed-object placement, cold neighbors and
ordinary mostly-cached cases were within control noise, with identical
payload and GET totals. These are shaped local cases, not a cloud
benchmark or a promise of general tail-latency reduction.

**Concurrent test:** hold the origin's exact response, prime eight pages,
then submit a range with two missing pages, an unaffordable range and a
smaller later range. Actual reserved bytes equal five pages. Twenty-four
overlapping speculative callers neither duplicate ownership nor strand
the reservation. Demand bytes are exact and two GETs suffice. Twenty
independent race runs passed.

Selected source SHA-256: `87cfc4b7e320b9fe9fda9292f9e96610e7c51c1040ab08e008920fd673d13eee`.

**Native qualification:** DF22 actual loopback offload, read, recall and
collect; DF23 native, raw and blocked spans plus restart and disk eviction;
all under race with the new ownership test (41.193 s). The restart test
kept 149 persistent disk hits and zero remote GETs. Standalone build,
single-file vet and exact reapplication passed.
