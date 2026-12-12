# DF80 ideas (future work only)

1. **Hedged single-page demand reads.** With background whole readers on the same objects, a foreground 4 KiB
   read's p99 rose from 168 ms (isolated) to 259-483 ms at 80 ms / 1 Gbit. Every wait over 20 ms was on a page
   that a large speculative run owned (p50 93, p90 232, max 590 ms). Demand slots (DF80) do not help here: the
   page is already in flight. A demand miss that waits on a speculative page for more than about one RTT could
   issue its own one-page GET and take whichever answer arrives first. That adds ~1 GET per hedge.
2. **One decode for verify -deep.** The whole-object pass decodes every remote record again after the pack
   stream has proven it: 660 of 1850 ms CPU unshaped, against 610 ms for the stream itself. LZRC decode is 79%
   of the total. Hashing objects during the stream would remove that second decode. It changes the shared
   verify logic, so it needs the authority owner, and the proof of equivalence that DF80's brief requires.
3. **Seeded-page admission.** verify -deep seeds every streamed page into the 1 GiB disk cache. On a store
   with more offloaded data than that, it evicts the readers' hot set. A seeded page could enter at the cold end
   of the LRU, or the disk cache could be skipped when the pack total exceeds the cache. Measure the hot-set hit
   rate after a deep verify on a store larger than the cache.
4. **Per-pack whole-object pass.** Checking the objects of each pack right after that pack is streamed would
   keep its seeded pages hot. Readahead then refetches nothing at any store size. This is ordering inside
   verify, so the owner's call, as for idea 2.
5. **Clustered second round trip.** Clustered 4 KiB reads cost ~1.85 GETs per 8-read cluster: the second GET
   is a neighbor the request's range did not cover. A request-range hint from manifestReader (not a guess) could
   fetch the cluster's whole span in one GET. Readahead deliberately ignores these short runs (its 3-miss
   threshold).
6. **Bandwidth estimate under continuous load.** remoteLink samples bandwidth only when nothing is in flight.
   A long busy period (recall, deep verify) keeps a stale estimate. That estimate sizes aheadBytes, pieceBytes
   and the scan-window rate timer. Sample per completed GET instead, from bytes over time-to-last-byte minus
   TTFB.
7. **Disk-cache put path.** Each page put calls statfs through cacheSpare. Batch the check per fill.
