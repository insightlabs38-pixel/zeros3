# MA2792: window single flight reduces duplication, not all latency

Read-only per-request sharing of an in-progress aligned window.
The joining caller rechecks its required span and retries ordinary
window fetch after an error. Header/digest validation is still done
by each consumer. Diagnostic same-binary comparison, not a sealed
default change.

- Four simultaneous reads of one window: 4 physical requests in
  stock, 1 with sharing. Two independent windows: 4→2, each byte
  checked. Complete short window tails work; incomplete records
  still fail the existing length condition.
- Real tiny signed cohort, cache off: 160–177 physical window
  fetches per 96 requests fell to 96; returned pack bytes fell from
  21.0–23.2 MB to 12.6 MB. Temporary allocation fell ~31–32%.
- Same cohort's second cache-off pass was slower in every timed
  pair (1.162× median wall). Warm cached phases sometimes improved.
  Wide cohort saves less: 175–177→158–162 window reads without
  cache, mixed wall timing and unchanged warm default-cache route.
- All 14,688 timed signed responses were exact. Do not select this
  change for throughput; preserve reproducible code and check
  smaller windows separately rather than serializing more reads.

The projected read-byte contrasts are LR818/MA2793. If a follow-up
pools scratch, do not recycle an evicted window while any callback
can still hold its view; first measure retention and tail latency.
