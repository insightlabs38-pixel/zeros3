# MA4368: scoped SQLite node decoding

Pinned DF117/118, independent from MA4364 and MA4366.
For short ranges materialize only selected entries while still
walking the entire authenticated index node and validating every
record's shape and frame boundary. Fall back to the incumbent
parser when at least half a node is needed. Test exact partial,
cross-node, dense and full reads with authentic SQLite overflow
pages. Count local allocated bytes, not latency or device reads.
