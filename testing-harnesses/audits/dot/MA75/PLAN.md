# MA75: model gap delta and exact ZN7 decode scheduling

Closed DF39 a87a40f2, contiguous 106991–108194 ending after
ncNumcore_runJobs. Consult adjacent session decodeWindow and gap helpers as
explicit dependencies rather than marking them reviewed in the ledger.
MA73 and LR45 covered sibling general-purpose window deltas. Do not port their
results blindly: the ncDcore production callers specifically encode
measurable model metadata and padding gaps over memory-backed readers.

1. Measure ZW1 model gap encoding for real model container headers plus
   generated compact/wide gaps. Examine default 4 MiB buffer, second SHA/scan
   reads, compact program and writer checks. Compare exact record bytes and
   compressed gap cost; ignore features unused by the model-facing call.
2. Native authenticated ReadRange: measure early and late-window lookup cost,
   overlapping/full-window decode output reuse, stats and directory scaling.
   Avoid per-range full window walks and repeated prefix sums when geometry
   makes the covering jobs exact. Analyze on-disk directory and adjacent
   payload-offset helper independently; preserve raw and derived source reads,
   each window digest and whole object proof.
3. Full DecodeTo: equal output and ordering, context cancellation, bounded
   scratch ownership across producer and ordered writer, multi-worker
   controls, short-write reporting and fully checked gaps. Treat global
   token acquisition separately; inspect nested reader behavior before
   extending the process cap to a previously serial path.
4. Exercise ordinary model history, range, closure, corruption and process
   resource tests, with separate exact stock controls and negative results.
   Next MA76 starts at 108195 unless the successor closed pin moves geometry.
