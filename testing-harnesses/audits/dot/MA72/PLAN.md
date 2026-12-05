# MA72: deep canonical splice and native child ranges
DF39 a87a40f2, contiguous source 101,763–103,052, the B10 kind-16 splice
section through repStageMem. Previous controls: B10, GF/DF splice work,
MA67 exact ZIP, MA70 window cache, LR44 compiled translation metadata.
1. Establish native tar/Parquet/SST overlap and whole fixtures; inspect
   verified body slice, child shape and all COPY/PAGE/REP output contracts.
   Measure logical positioned bytes/calls, useful and speculative work,
   request-local allocation and cached metadata. Hold output proof unchanged.
2. Isolate no-extra-copy table adoption and bounded segment allocation,
   visible COPY scratch and narrow deep-body read-ahead reuse. Include mixed
   codecs, sparse boundary intervals, speculative-read error fallback, walk
   reachability and exact cold/warm validation. Do not assume a wider buffer
   is faster; use measured byte/call crossovers.
3. Review hard codec detection and planner/construct/stage paths. Use native
   requested-range and whole proofs and B10 affected tests; measure child
   paths separately rather than replay prior ZIP results. Preserve useful
   candidates and negative findings without changing the wire or feature gates.
