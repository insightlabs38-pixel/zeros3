# MA4372: cold one-node address lookup need not allocate the roster map

Compare the same borrowed-roster range path with and without its
existing fresh declaration map. For a one-node range, exact
size handling preserves last declaration when an address is
repeated. Multi-node and already warm calls still use incumbent
logic. Exact component/body reads in ordinary and race.

4,096 generated and independently verified node records: 64
fresh one-byte-range-like requests (32 bytes each) allocate
25.49 → 0.305 MB, on both first and last nodes. Same-call
series allocates 0.682 → 0.289 MB. That repeated result can
hide added CPU if the old map is built only once. These are
synthetic roster allocation measurements, not real database
heap, latency or deployment advice. MA4376 measures that cost.
