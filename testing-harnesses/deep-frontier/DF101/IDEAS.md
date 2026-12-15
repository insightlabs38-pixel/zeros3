# DF101 ideas (future only)

- Mark-derived lifetime class: the reachability mark already separates current roots from history and
  snapshot roots, so a carry class bit costs nothing there. It is worth re-trying only with a minimum class
  size (no half packs) and on more real version traces. The git trace gained 2-7% byte-hours. Zipf gained
  nothing, and records copied rose 21-24% (raw/lifetime-*.tsv).
- Compact pack index: 52 B/record is 4.1% of a compressed /usr/include store. Prefix-truncated digests plus
  delta-coded offsets could save ~30 B/record. This is a format change (new feature gate); price it against
  G1 and the index-cache code.
- Txn units at tiny sizes: a unit payload carrying the frames' manifests by reference would cut the 1 KiB
  unit excess (+21% before repack). This is a txn format change; F35 owns durable-ingest scheduling.
- Spread the one-time migration: on a store with tens of thousands of loose pieces, the first packing pass
  raises GET p99 to 3-4 ms, and the DF92 rmdir tail takes ~32 passes at 100k. A per-pass file cap on packing
  and drops, plus a larger rmdir slice when no reader is waiting, would trade pass count for a flatter p99.
- Loose packing of fresh churn: today new pieces wait for the DF85 rent (hours). A server with steady
  authority churn would hold about one hour of pieces loose. If that matters, a per-store rent scale (as for
  segments) is the knob, not a new rule.
